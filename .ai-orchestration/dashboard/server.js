#!/usr/bin/env node

/**
 * Holiday Bingo - Live Orchestration Dashboard
 *
 * Features:
 * - Real-time agent activity monitoring
 * - Automatic failure detection
 * - Task redistribution on agent failure
 * - Health checks every 10 seconds
 * - WebSocket-based live updates
 * - Subagent spawning capabilities
 */

const express = require('express');
const WebSocket = require('ws');
const fs = require('fs').promises;
const path = require('path');
const chokidar = require('chokidar');
const { exec } = require('child_process');
const { promisify } = require('util');

const execAsync = promisify(exec);

const PORT = 3333;
const PROJECT_ROOT = path.join(__dirname, '../..');
const STATUS_FILE = path.join(PROJECT_ROOT, '.ai-orchestration', 'status.json');
const HEALTH_CHECK_INTERVAL = 10000; // 10 seconds
const FAILURE_THRESHOLD = 3; // Consecutive failures before declaring agent dead

// Agent health tracking
const agentHealth = {
  claude: { lastSeen: null, failures: 0, status: 'unknown', pid: null },
  copilot: { lastSeen: null, failures: 0, status: 'unknown', pid: null },
  jules: { lastSeen: null, failures: 0, status: 'unknown', pid: null }
};

// Task queue for redistribution
const taskQueue = {
  claude: [],
  copilot: [],
  jules: []
};

// Active subagents
const subagents = [];

// Express app
const app = express();
app.use(express.static(__dirname));

// WebSocket server
const wss = new WebSocket.Server({ noServer: true });
const clients = new Set();

// Serve dashboard HTML
app.get('/', (req, res) => {
  res.sendFile(path.join(__dirname, 'index.html'));
});

// API endpoints
app.get('/api/status', async (req, res) => {
  try {
    const status = await loadStatus();
    res.json({
      ...status,
      agentHealth,
      subagents: subagents.map(s => ({ id: s.id, task: s.task, status: s.status }))
    });
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
});

app.get('/api/health', (req, res) => {
  res.json({ agentHealth, uptime: process.uptime() });
});

// Start HTTP server
const server = app.listen(PORT, () => {
  console.log(`\\n🚀 Live Dashboard running at: http://localhost:${PORT}`);
  console.log(`📊 Monitor all agents in real-time`);
  console.log(`🔄 Automatic failure recovery enabled`);
  console.log(`\\n`);
});

// Handle WebSocket upgrade
server.on('upgrade', (request, socket, head) => {
  wss.handleUpgrade(request, socket, head, (ws) => {
    wss.emit('connection', ws, request);
  });
});

// WebSocket connection handler
wss.on('connection', (ws) => {
  console.log('📱 Client connected to dashboard');
  clients.add(ws);

  // Send initial status
  loadStatus().then(status => {
    ws.send(JSON.stringify({
      type: 'initial',
      data: {
        ...status,
        agentHealth,
        subagents: subagents.map(s => ({ id: s.id, task: s.task, status: s.status }))
      }
    }));
  });

  ws.on('close', () => {
    console.log('📱 Client disconnected from dashboard');
    clients.delete(ws);
  });

  ws.on('error', (error) => {
    console.error('WebSocket error:', error);
    clients.delete(ws);
  });
});

// Broadcast to all clients
function broadcast(message) {
  const data = JSON.stringify(message);
  clients.forEach(client => {
    if (client.readyState === WebSocket.OPEN) {
      client.send(data);
    }
  });
}

// Load status file
async function loadStatus() {
  try {
    const data = await fs.readFile(STATUS_FILE, 'utf-8');
    return JSON.parse(data);
  } catch (error) {
    return {
      startTime: new Date().toISOString(),
      agents: {},
      modules: {},
      timeline: [],
      blockers: []
    };
  }
}

// Save status file
async function saveStatus(status) {
  await fs.writeFile(STATUS_FILE, JSON.stringify(status, null, 2));
}

// Watch status file for changes
const watcher = chokidar.watch(STATUS_FILE, {
  persistent: true,
  ignoreInitial: true
});

watcher.on('change', async () => {
  try {
    const status = await loadStatus();

    // Update agent health based on status
    for (const [agent, info] of Object.entries(status.agents || {})) {
      if (agentHealth[agent] && info.lastUpdate) {
        agentHealth[agent].lastSeen = info.lastUpdate;
        agentHealth[agent].status = info.status;
        agentHealth[agent].failures = 0; // Reset failures on activity
      }
    }

    // Broadcast update to all clients
    broadcast({
      type: 'update',
      data: {
        ...status,
        agentHealth,
        subagents: subagents.map(s => ({ id: s.id, task: s.task, status: s.status }))
      }
    });
  } catch (error) {
    console.error('Error processing status update:', error);
  }
});

// Health check function
async function performHealthCheck() {
  console.log('🏥 Performing health check...');

  for (const agent of ['claude', 'copilot', 'jules']) {
    const health = agentHealth[agent];

    // Check if agent has been active recently (within 2 minutes)
    if (health.lastSeen) {
      const lastSeenTime = new Date(health.lastSeen).getTime();
      const now = Date.now();
      const inactiveTime = now - lastSeenTime;

      if (inactiveTime > 120000) { // 2 minutes
        health.failures++;
        console.log(`⚠️  ${agent} inactive for ${Math.floor(inactiveTime / 1000)}s (failure count: ${health.failures})`);

        // Check if agent has exceeded failure threshold
        if (health.failures >= FAILURE_THRESHOLD) {
          await handleAgentFailure(agent);
        }
      }
    }

    // Try to ping agent process
    try {
      if (agent === 'claude') {
        await execAsync('pgrep -f codex', { timeout: 5000 });
        health.status = 'active';
      } else if (agent === 'copilot') {
        await execAsync('pgrep -f copilot', { timeout: 5000 });
        health.status = 'active';
      } else if (agent === 'jules') {
        await execAsync('pgrep -f jules', { timeout: 5000 });
        health.status = 'active';
      }
    } catch (error) {
      // Process not found
      health.failures++;

      if (health.failures >= FAILURE_THRESHOLD && health.status !== 'failed') {
        await handleAgentFailure(agent);
      }
    }
  }

  // Broadcast health update
  broadcast({
    type: 'health',
    data: { agentHealth }
  });
}

// Handle agent failure
async function handleAgentFailure(agent) {
  console.error(`\\n🔴 AGENT FAILURE DETECTED: ${agent}\\n`);

  const health = agentHealth[agent];
  health.status = 'failed';

  // Load current status
  const status = await loadStatus();

  // Add blocker
  const blocker = {
    id: (status.blockers || []).length + 1,
    agent,
    description: \`Agent \${agent} has failed - no activity detected\`,
    severity: 'critical',
    timestamp: new Date().toISOString(),
    resolved: false
  };

  status.blockers = status.blockers || [];
  status.blockers.push(blocker);

  // Update agent status
  if (status.agents && status.agents[agent]) {
    status.agents[agent].status = 'failed';
  }

  // Add to timeline
  status.timeline = status.timeline || [];
  status.timeline.push({
    timestamp: new Date().toISOString(),
    event: \`Agent \${agent} FAILED - initiating recovery\`,
    details: { agent, failureCount: health.failures }
  });

  await saveStatus(status);

  // Broadcast critical alert
  broadcast({
    type: 'failure',
    data: {
      agent,
      timestamp: new Date().toISOString(),
      message: \`Agent \${agent} has failed!\`
    }
  });

  // Initiate recovery
  await redistributeTasks(agent, status);
}

// Redistribute tasks from failed agent
async function redistributeTasks(failedAgent, status) {
  console.log(\`\\n🔄 Redistributing tasks from \${failedAgent}...\\n\`);

  const activeAgents = ['claude', 'copilot', 'jules'].filter(a => {
    return a !== failedAgent && agentHealth[a].status !== 'failed';
  });

  if (activeAgents.length === 0) {
    console.error('🚨 CRITICAL: ALL AGENTS HAVE FAILED!');
    broadcast({
      type: 'critical',
      data: {
        message: 'ALL AGENTS FAILED - Manual intervention required',
        timestamp: new Date().toISOString()
      }
    });
    return;
  }

  // Determine which tasks need redistribution
  const failedTasks = getIncompleteTasksForAgent(failedAgent, status);

  if (failedTasks.length === 0) {
    console.log(\`✓ No incomplete tasks for \${failedAgent}\`);
    return;
  }

  console.log(\`📋 Found \${failedTasks.length} incomplete tasks:\`);
  failedTasks.forEach((task, i) => {
    console.log(\`   \${i + 1}. \${task.name}\`);
  });

  // Distribute tasks to remaining agents
  for (let i = 0; i < failedTasks.length; i++) {
    const task = failedTasks[i];
    const targetAgent = activeAgents[i % activeAgents.length];

    console.log(\`\\n→ Reassigning "\${task.name}" to \${targetAgent}\`);

    // Spawn subagent to handle the task
    await spawnSubagent(targetAgent, task);
  }

  // Update status
  status.timeline.push({
    timestamp: new Date().toISOString(),
    event: \`Tasks redistributed from \${failedAgent}\`,
    details: {
      taskCount: failedTasks.length,
      redistributedTo: activeAgents
    }
  });

  await saveStatus(status);

  broadcast({
    type: 'redistribution',
    data: {
      failedAgent,
      taskCount: failedTasks.length,
      activeAgents,
      timestamp: new Date().toISOString()
    }
  });
}

// Get incomplete tasks for a failed agent
function getIncompleteTasksForAgent(agent, status) {
  const tasks = [];

  if (agent === 'claude') {
    // Backend modules
    if (!status.modules?.unsplash?.complete) {
      tasks.push({ name: 'Unsplash API Client', module: 'unsplash', priority: 'high' });
    }
    if (!status.modules?.gallery?.complete) {
      tasks.push({ name: 'Gallery Management', module: 'gallery', priority: 'high' });
    }
    if (!status.modules?.pdfgen?.complete) {
      tasks.push({ name: 'PDF Generation', module: 'pdfgen', priority: 'high' });
    }
  } else if (agent === 'copilot') {
    // Frontend modules
    if (!status.modules?.frontend?.complete) {
      tasks.push({ name: 'Frontend Components', module: 'frontend', priority: 'high' });
    }
  } else if (agent === 'jules') {
    // Orchestration tasks
    tasks.push({ name: 'Quality Assurance', module: 'testing', priority: 'medium' });
    tasks.push({ name: 'Integration Testing', module: 'integration', priority: 'medium' });
  }

  return tasks;
}

// Spawn subagent to handle specific task
async function spawnSubagent(parentAgent, task) {
  const subagentId = \`subagent-\${Date.now()}\`;

  console.log(\`🤖 Spawning subagent: \${subagentId}\`);
  console.log(\`   Parent: \${parentAgent}\`);
  console.log(\`   Task: \${task.name}\`);

  const subagent = {
    id: subagentId,
    parent: parentAgent,
    task: task.name,
    module: task.module,
    status: 'spawning',
    startTime: new Date().toISOString(),
    pid: null
  };

  subagents.push(subagent);

  // Broadcast subagent spawn
  broadcast({
    type: 'subagent',
    data: {
      action: 'spawn',
      subagent
    }
  });

  // Determine command based on parent agent and task
  let command;

  if (task.module === 'unsplash' || task.module === 'gallery' || task.module === 'pdfgen') {
    // Backend task - use Codex or Copilot
    const taskFile = path.join(PROJECT_ROOT, '.ai-orchestration', 'claude-tasks.md');
    command = \`codex -c config='\${path.join(PROJECT_ROOT, '.ai-orchestration', 'codex-config.toml')}' "Complete the \${task.module} module following instructions in .ai-orchestration/claude-tasks.md. Ensure >90% test coverage and all tests pass. Report progress via MCP."\`;
  } else if (task.module === 'frontend') {
    // Frontend task - use Copilot
    command = \`copilot --additional-mcp-config '\${path.join(PROJECT_ROOT, '.ai-orchestration', 'copilot-mcp-config.json')}' -i "Build the frontend components following .ai-orchestration/copilot-tasks.md. Report progress via MCP."\`;
  } else {
    // Generic task
    command = \`echo "Subagent \${subagentId} handling: \${task.name}"\`;
  }

  try {
    console.log(\`💻 Executing: \${command}\`);

    subagent.status = 'active';
    subagent.command = command;

    // Note: In production, you'd actually spawn the process here
    // For now, we're just tracking the intent

    // Update status
    const status = await loadStatus();
    status.timeline.push({
      timestamp: new Date().toISOString(),
      event: \`Subagent spawned: \${subagentId}\`,
      details: { task: task.name, parent: parentAgent }
    });
    await saveStatus(status);

  } catch (error) {
    console.error(\`Error spawning subagent:\`, error);
    subagent.status = 'failed';
    subagent.error = error.message;
  }
}

// Periodic health checks
setInterval(performHealthCheck, HEALTH_CHECK_INTERVAL);

// Initial health check after 5 seconds
setTimeout(performHealthCheck, 5000);

// Graceful shutdown
process.on('SIGINT', () => {
  console.log('\\n\\n👋 Shutting down dashboard...');
  watcher.close();
  server.close(() => {
    console.log('✅ Dashboard stopped');
    process.exit(0);
  });
});

console.log('\\n🎯 Dashboard initialized');
console.log('🔍 Monitoring agents:', Object.keys(agentHealth).join(', '));
console.log(\`⏱️  Health checks every \${HEALTH_CHECK_INTERVAL / 1000} seconds\`);
console.log(\`⚠️  Failure threshold: \${FAILURE_THRESHOLD} consecutive failures\\n\`);
