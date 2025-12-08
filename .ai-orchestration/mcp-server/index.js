#!/usr/bin/env node

/**
 * Holiday Bingo Orchestration MCP Server
 *
 * Provides coordination tools for multi-agent development:
 * - Task status tracking
 * - Progress monitoring
 * - Test coverage reporting
 * - Build status checking
 * - Agent coordination
 */

import { Server } from '@modelcontextprotocol/sdk/server/index.js';
import { StdioServerTransport } from '@modelcontextprotocol/sdk/server/stdio.js';
import {
  CallToolRequestSchema,
  ListToolsRequestSchema,
} from '@modelcontextprotocol/sdk/types.js';
import { exec } from 'child_process';
import { promisify } from 'util';
import { readFile, writeFile } from 'fs/promises';
import { join } from 'path';

const execAsync = promisify(exec);

// Get project root (2 levels up from .ai-orchestration/mcp-server/)
const PROJECT_ROOT = join(process.cwd(), '../..');
const STATUS_FILE = join(PROJECT_ROOT, '.ai-orchestration', 'status.json');

// Initialize status tracking
let orchestrationStatus = {
  startTime: null,
  agents: {
    claude: { status: 'pending', currentTask: null, progress: 0, lastUpdate: null },
    copilot: { status: 'pending', currentTask: null, progress: 0, lastUpdate: null },
    jules: { status: 'active', currentTask: 'orchestrating', progress: 0, lastUpdate: null }
  },
  modules: {
    unsplash: { complete: false, coverage: 0, testsPassing: false },
    gallery: { complete: false, coverage: 0, testsPassing: false },
    pdfgen: { complete: false, coverage: 0, testsPassing: false },
    frontend: { complete: false, componentCount: 0, buildStatus: 'pending' }
  },
  timeline: [],
  blockers: []
};

// MCP Server setup
const server = new Server(
  {
    name: 'holiday-bingo-orchestrator',
    version: '1.0.0',
  },
  {
    capabilities: {
      tools: {},
    },
  }
);

// Tool definitions
const TOOLS = [
  {
    name: 'update_agent_status',
    description: 'Update the status of a specific agent (claude, copilot, jules)',
    inputSchema: {
      type: 'object',
      properties: {
        agent: {
          type: 'string',
          enum: ['claude', 'copilot', 'jules'],
          description: 'The agent to update'
        },
        status: {
          type: 'string',
          enum: ['pending', 'active', 'blocked', 'completed'],
          description: 'Current status of the agent'
        },
        currentTask: {
          type: 'string',
          description: 'What the agent is currently working on'
        },
        progress: {
          type: 'number',
          minimum: 0,
          maximum: 100,
          description: 'Progress percentage (0-100)'
        }
      },
      required: ['agent', 'status']
    }
  },
  {
    name: 'update_module_status',
    description: 'Update the status of a specific module',
    inputSchema: {
      type: 'object',
      properties: {
        module: {
          type: 'string',
          enum: ['unsplash', 'gallery', 'pdfgen', 'frontend'],
          description: 'The module to update'
        },
        complete: {
          type: 'boolean',
          description: 'Whether the module is complete'
        },
        coverage: {
          type: 'number',
          description: 'Test coverage percentage'
        },
        testsPassing: {
          type: 'boolean',
          description: 'Whether all tests are passing'
        }
      },
      required: ['module']
    }
  },
  {
    name: 'get_orchestration_status',
    description: 'Get the current status of the entire orchestration',
    inputSchema: {
      type: 'object',
      properties: {},
      required: []
    }
  },
  {
    name: 'check_test_coverage',
    description: 'Check test coverage for Go modules',
    inputSchema: {
      type: 'object',
      properties: {
        module: {
          type: 'string',
          description: 'Specific module to check (unsplash, gallery, pdfgen) or "all"'
        }
      },
      required: []
    }
  },
  {
    name: 'run_tests',
    description: 'Run tests for specified modules',
    inputSchema: {
      type: 'object',
      properties: {
        module: {
          type: 'string',
          description: 'Module to test (unsplash, gallery, pdfgen) or "all"'
        },
        verbose: {
          type: 'boolean',
          description: 'Whether to run in verbose mode'
        }
      },
      required: []
    }
  },
  {
    name: 'check_build_status',
    description: 'Check if the project builds successfully',
    inputSchema: {
      type: 'object',
      properties: {},
      required: []
    }
  },
  {
    name: 'add_blocker',
    description: 'Report a blocker that needs attention',
    inputSchema: {
      type: 'object',
      properties: {
        agent: {
          type: 'string',
          description: 'Which agent is blocked'
        },
        description: {
          type: 'string',
          description: 'Description of the blocker'
        },
        severity: {
          type: 'string',
          enum: ['low', 'medium', 'high', 'critical'],
          description: 'Severity of the blocker'
        }
      },
      required: ['agent', 'description', 'severity']
    }
  },
  {
    name: 'resolve_blocker',
    description: 'Mark a blocker as resolved',
    inputSchema: {
      type: 'object',
      properties: {
        blockerId: {
          type: 'number',
          description: 'ID of the blocker to resolve'
        },
        resolution: {
          type: 'string',
          description: 'How the blocker was resolved'
        }
      },
      required: ['blockerId', 'resolution']
    }
  },
  {
    name: 'get_time_remaining',
    description: 'Get the time remaining in the 90-minute sprint',
    inputSchema: {
      type: 'object',
      properties: {},
      required: []
    }
  }
];

// Tool handlers
async function handleUpdateAgentStatus(args) {
  const { agent, status, currentTask, progress } = args;

  orchestrationStatus.agents[agent] = {
    ...orchestrationStatus.agents[agent],
    status,
    currentTask: currentTask || orchestrationStatus.agents[agent].currentTask,
    progress: progress !== undefined ? progress : orchestrationStatus.agents[agent].progress,
    lastUpdate: new Date().toISOString()
  };

  orchestrationStatus.timeline.push({
    timestamp: new Date().toISOString(),
    event: `${agent} status updated`,
    details: { status, currentTask, progress }
  });

  await saveStatus();

  return {
    content: [{
      type: 'text',
      text: `Updated ${agent} status to ${status}. Current task: ${currentTask || 'none'}, Progress: ${progress || 0}%`
    }]
  };
}

async function handleUpdateModuleStatus(args) {
  const { module, complete, coverage, testsPassing } = args;

  orchestrationStatus.modules[module] = {
    ...orchestrationStatus.modules[module],
    complete: complete !== undefined ? complete : orchestrationStatus.modules[module].complete,
    coverage: coverage !== undefined ? coverage : orchestrationStatus.modules[module].coverage,
    testsPassing: testsPassing !== undefined ? testsPassing : orchestrationStatus.modules[module].testsPassing
  };

  orchestrationStatus.timeline.push({
    timestamp: new Date().toISOString(),
    event: `${module} module updated`,
    details: { complete, coverage, testsPassing }
  });

  await saveStatus();

  return {
    content: [{
      type: 'text',
      text: `Updated ${module} module. Complete: ${complete}, Coverage: ${coverage}%, Tests passing: ${testsPassing}`
    }]
  };
}

async function handleGetOrchestrationStatus() {
  const elapsed = orchestrationStatus.startTime
    ? Math.floor((Date.now() - new Date(orchestrationStatus.startTime).getTime()) / 1000 / 60)
    : 0;

  const remaining = Math.max(0, 90 - elapsed);

  const statusReport = {
    timeElapsed: `${elapsed} minutes`,
    timeRemaining: `${remaining} minutes`,
    agents: orchestrationStatus.agents,
    modules: orchestrationStatus.modules,
    blockers: orchestrationStatus.blockers.filter(b => !b.resolved),
    overallProgress: calculateOverallProgress()
  };

  return {
    content: [{
      type: 'text',
      text: JSON.stringify(statusReport, null, 2)
    }]
  };
}

async function handleCheckTestCoverage(args) {
  const { module = 'all' } = args;

  try {
    const modulePath = module === 'all' ? './pkg/...' : `./pkg/${module}`;
    const { stdout } = await execAsync(`cd ${PROJECT_ROOT} && go test ${modulePath} -cover`, {
      cwd: PROJECT_ROOT
    });

    // Parse coverage from output
    const coverageRegex = /coverage: ([\d.]+)% of statements/g;
    const matches = [...stdout.matchAll(coverageRegex)];

    const results = matches.map(match => ({
      coverage: parseFloat(match[1]),
      passes: !stdout.includes('FAIL')
    }));

    return {
      content: [{
        type: 'text',
        text: `Coverage results:\n${stdout}`
      }]
    };
  } catch (error) {
    return {
      content: [{
        type: 'text',
        text: `Error checking coverage: ${error.message}`
      }],
      isError: true
    };
  }
}

async function handleRunTests(args) {
  const { module = 'all', verbose = false } = args;

  try {
    const modulePath = module === 'all' ? './pkg/...' : `./pkg/${module}`;
    const verboseFlag = verbose ? '-v' : '';
    const { stdout, stderr } = await execAsync(
      `cd ${PROJECT_ROOT} && go test ${modulePath} ${verboseFlag} -cover`,
      { cwd: PROJECT_ROOT }
    );

    const output = stdout + (stderr ? `\nErrors:\n${stderr}` : '');

    return {
      content: [{
        type: 'text',
        text: output || 'No test output'
      }]
    };
  } catch (error) {
    return {
      content: [{
        type: 'text',
        text: `Tests failed:\n${error.stdout || ''}\n${error.stderr || ''}`
      }],
      isError: true
    };
  }
}

async function handleCheckBuildStatus() {
  try {
    const { stdout, stderr } = await execAsync(`cd ${PROJECT_ROOT} && go build ./...`, {
      cwd: PROJECT_ROOT
    });

    return {
      content: [{
        type: 'text',
        text: `Build successful!\n${stdout}`
      }]
    };
  } catch (error) {
    return {
      content: [{
        type: 'text',
        text: `Build failed:\n${error.stdout || ''}\n${error.stderr || ''}`
      }],
      isError: true
    };
  }
}

async function handleAddBlocker(args) {
  const { agent, description, severity } = args;

  const blocker = {
    id: orchestrationStatus.blockers.length + 1,
    agent,
    description,
    severity,
    timestamp: new Date().toISOString(),
    resolved: false
  };

  orchestrationStatus.blockers.push(blocker);

  orchestrationStatus.timeline.push({
    timestamp: new Date().toISOString(),
    event: 'Blocker reported',
    details: blocker
  });

  await saveStatus();

  return {
    content: [{
      type: 'text',
      text: `Blocker #${blocker.id} added: ${description} (Severity: ${severity})`
    }]
  };
}

async function handleResolveBlocker(args) {
  const { blockerId, resolution } = args;

  const blocker = orchestrationStatus.blockers.find(b => b.id === blockerId);

  if (!blocker) {
    return {
      content: [{
        type: 'text',
        text: `Blocker #${blockerId} not found`
      }],
      isError: true
    };
  }

  blocker.resolved = true;
  blocker.resolution = resolution;
  blocker.resolvedAt = new Date().toISOString();

  orchestrationStatus.timeline.push({
    timestamp: new Date().toISOString(),
    event: 'Blocker resolved',
    details: { blockerId, resolution }
  });

  await saveStatus();

  return {
    content: [{
      type: 'text',
      text: `Blocker #${blockerId} resolved: ${resolution}`
    }]
  };
}

async function handleGetTimeRemaining() {
  if (!orchestrationStatus.startTime) {
    return {
      content: [{
        type: 'text',
        text: 'Sprint has not started yet. Call start_sprint to begin.'
      }]
    };
  }

  const elapsed = Math.floor((Date.now() - new Date(orchestrationStatus.startTime).getTime()) / 1000 / 60);
  const remaining = Math.max(0, 90 - elapsed);

  return {
    content: [{
      type: 'text',
      text: `Time elapsed: ${elapsed} minutes\nTime remaining: ${remaining} minutes\nDeadline: ${remaining === 0 ? 'OVERDUE' : remaining < 10 ? 'CRITICAL' : 'On track'}`
    }]
  };
}

// Helper functions
function calculateOverallProgress() {
  const moduleProgress = Object.values(orchestrationStatus.modules).reduce((acc, mod) => {
    return acc + (mod.complete ? 100 : (mod.coverage || 0));
  }, 0) / 4;

  return Math.round(moduleProgress);
}

async function saveStatus() {
  try {
    await writeFile(STATUS_FILE, JSON.stringify(orchestrationStatus, null, 2));
  } catch (error) {
    console.error('Failed to save status:', error);
  }
}

async function loadStatus() {
  try {
    const data = await readFile(STATUS_FILE, 'utf-8');
    orchestrationStatus = JSON.parse(data);
  } catch (error) {
    // File doesn't exist yet, use defaults
    orchestrationStatus.startTime = new Date().toISOString();
    await saveStatus();
  }
}

// Register handlers
server.setRequestHandler(ListToolsRequestSchema, async () => ({
  tools: TOOLS
}));

server.setRequestHandler(CallToolRequestSchema, async (request) => {
  const { name, arguments: args } = request.params;

  try {
    switch (name) {
      case 'update_agent_status':
        return await handleUpdateAgentStatus(args);
      case 'update_module_status':
        return await handleUpdateModuleStatus(args);
      case 'get_orchestration_status':
        return await handleGetOrchestrationStatus();
      case 'check_test_coverage':
        return await handleCheckTestCoverage(args);
      case 'run_tests':
        return await handleRunTests(args);
      case 'check_build_status':
        return await handleCheckBuildStatus();
      case 'add_blocker':
        return await handleAddBlocker(args);
      case 'resolve_blocker':
        return await handleResolveBlocker(args);
      case 'get_time_remaining':
        return await handleGetTimeRemaining();
      default:
        throw new Error(`Unknown tool: ${name}`);
    }
  } catch (error) {
    return {
      content: [{
        type: 'text',
        text: `Error executing ${name}: ${error.message}`
      }],
      isError: true
    };
  }
});

// Start server
async function main() {
  await loadStatus();

  const transport = new StdioServerTransport();
  await server.connect(transport);

  console.error('Holiday Bingo Orchestration MCP Server running...');
}

main().catch((error) => {
  console.error('Fatal error:', error);
  process.exit(1);
});
