# 🚀 Holiday Bingo - Multi-Agent Orchestration Setup

## Overview

This orchestration system coordinates **three AI agents** to build the Holiday Bingo application in 90 minutes:

- **Jules (Gemini)** - Primary Orchestrator & Quality Assurance
- **Codex (Claude)** - Backend Heavy Lifting (Go modules)
- **Copilot (GPT)** - Frontend & Wails Integration

## Architecture

```
                    ┌─────────────────┐
                    │  Jules (Gemini) │
                    │   ORCHESTRATOR  │
                    └────────┬────────┘
                             │
              ┌──────────────┼──────────────┐
              │              │              │
              ▼              ▼              ▼
     ┌────────────┐  ┌────────────┐  ┌────────────┐
     │   Codex    │  │  Copilot   │  │    MCP     │
     │  (Claude)  │  │   (GPT)    │  │   Server   │
     │  Backend   │  │  Frontend  │  │Coordination│
     └────────────┘  └────────────┘  └────────────┘
              │              │              │
              └──────────────┼──────────────┘
                             │
                             ▼
                    ┌─────────────────┐
                    │   Git Repo      │
                    │ holiday-bin_go  │
                    └─────────────────┘
```

## Prerequisites

### 1. Install Required CLI Tools

**Windows (PowerShell):**
```powershell
# Install Node.js from https://nodejs.org/ first

# Install all CLI tools
npm install -g @openai/codex
npm install -g @github/copilot
npm install -g @google/jules

# Verify installations
codex --version
copilot --version
jules --version
```

**Linux/Mac (Bash):**
```bash
# Install Node.js first (if not installed)
curl -fsSL https://deb.nodesource.com/setup_lts.x | sudo -E bash -
sudo apt-get install -y nodejs

# Install all CLI tools
npm install -g @openai/codex
npm install -g @github/copilot
npm install -g @google/jules

# Verify installations
codex --version
copilot --version
jules --version
```

### 2. Authenticate All Tools

**Codex:**
```bash
codex login
# Opens browser for ChatGPT Plus/Pro authentication
```

**Copilot:**
```bash
copilot /login
# Authenticate with GitHub (requires Copilot subscription)
```

**Jules:**
1. Visit https://jules.google.com
2. Sign in with Google account
3. Connect your GitHub repository: `ginjaninja78/holiday-bin_go`
4. Verify locally:
```bash
jules remote list --session
```

### 3. Install MCP Server Dependencies

```bash
cd .ai-orchestration/mcp-server
npm install
cd ../..
```

### 4. Install Go Dependencies

```bash
go get github.com/mattn/go-sqlite3
go get github.com/jung-kurt/gofpdf
go get github.com/nfnt/resize
go mod tidy
```

## Quick Start

### Option A: Automated Launch (Recommended)

**Windows:**
```powershell
.\.ai-orchestration\launch-orchestration.ps1
```

**Linux/Mac:**
```bash
./.ai-orchestration/launch-orchestration.sh
```

This will:
1. ✓ Verify all tool installations
2. ✓ Install MCP server dependencies
3. ✓ Initialize orchestration status tracking
4. ✓ Launch all agents in separate terminals
5. ✓ Start continuous test monitoring
6. ✓ Display real-time progress dashboard

### Option B: Manual Launch

If you prefer to control each agent manually:

**Terminal 1: Jules (Orchestrator)**
```bash
jules new "Act as primary orchestrator for Holiday Bingo sprint following .ai-orchestration/jules-orchestrator.md instructions. Monitor all agents, coordinate handoffs, ensure >90% test coverage, and deliver working product in 90 minutes."
```

**Terminal 2: Codex (Backend)**
```bash
codex -c config='.ai-orchestration/codex-config.toml' "Complete the three backend modules (unsplash, gallery, pdfgen) following .ai-orchestration/claude-tasks.md. Ensure >90% test coverage, all tests pass, and PDF file sizes <100KB per page. Use MCP orchestration server to report progress."
```

**Terminal 3: Copilot (Frontend)**
```bash
copilot --additional-mcp-config '.ai-orchestration/copilot-mcp-config.json' -i "Build the React frontend and Wails integration following .ai-orchestration/copilot-tasks.md. Create GameDisplay, SettingsPanel, and GameSetupPanel components. Use MCP orchestration server to report progress."
```

**Terminal 4: Test Monitor**
```bash
watch -n 30 'go test ./pkg/... -cover -short'
```

## Monitoring Progress

### Real-Time Dashboard

The launch script automatically opens a progress dashboard showing:
- ⏱️ Time elapsed / remaining
- 🤖 Agent status (pending, active, blocked, completed)
- 📦 Module completion & test coverage
- 🚫 Active blockers
- 📊 Overall progress

### Status File

Check `.ai-orchestration/status.json` for detailed orchestration state:

```bash
# View current status
cat .ai-orchestration/status.json | jq

# Watch status in real-time
watch -n 5 'cat .ai-orchestration/status.json | jq'
```

### Test Coverage

```bash
# Check coverage for all modules
go test ./pkg/... -cover

# Generate HTML coverage report
go test ./pkg/... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html

# Open in browser
open coverage.html  # Mac
xdg-open coverage.html  # Linux
start coverage.html  # Windows
```

## MCP Server Tools

The orchestration MCP server provides these tools to all agents:

### Status Management
- `update_agent_status` - Update agent progress
- `update_module_status` - Update module completion
- `get_orchestration_status` - View full status

### Testing & Quality
- `check_test_coverage` - Check Go test coverage
- `run_tests` - Execute tests
- `check_build_status` - Verify build succeeds

### Coordination
- `add_blocker` - Report blockers
- `resolve_blocker` - Mark blockers resolved
- `get_time_remaining` - Check sprint time

## Agent Responsibilities

### Jules (Orchestrator) - 90 minutes
- Monitor all agent progress every 15 minutes
- Coordinate handoffs between agents
- Ensure quality standards (>90% coverage)
- Run integration tests
- Make strategic decisions
- Deploy final product

**Key Tasks:**
1. Continuous monitoring (T+0 to T+90)
2. Task coordination (T+0 to T+65)
3. Quality assurance (T+60 to T+80)
4. Deployment (T+80 to T+90)

### Codex (Backend) - 60 minutes
- Build `pkg/unsplash` (15 min)
- Build `pkg/gallery` (20 min)
- Build `pkg/pdfgen` (25 min)
- Achieve >90% test coverage
- Ensure all tests pass
- PDF files <100KB per page

### Copilot (Frontend) - 45 minutes
- Build React components (25 min)
- Wails integration (10 min)
- Frontend pages (10 min)
- Ensure components render correctly
- Test Go ↔ React communication

## Timeline

```
T+0   : Start sprint (all agents begin)
T+15  : Unsplash module complete
T+35  : Gallery module complete
T+45  : Frontend components complete
T+60  : PDF module complete, backend done
T+65  : All development complete
T+65-80: Integration testing
T+80-90: Deployment & final validation
T+90  : DEADLINE - Product delivered
```

## Success Criteria

**Must Achieve:**
- ✅ All Go modules compile without errors
- ✅ All tests pass (100% success rate)
- ✅ Test coverage >90% for each module
- ✅ PDF file sizes <100KB per page
- ✅ Frontend renders correctly
- ✅ Wails app launches successfully
- ✅ Integration tests pass
- ✅ Windows executable generated
- ✅ Completed within 90 minutes

**Nice to Have:**
- Performance optimizations
- Error handling polish
- UI/UX enhancements
- Additional test scenarios

## Troubleshooting

### Issue: MCP Server Fails to Start

```bash
# Reinstall dependencies
cd .ai-orchestration/mcp-server
rm -rf node_modules package-lock.json
npm install
```

### Issue: Agent Not Reporting Progress

Check agent can access MCP server:

**Codex:**
```bash
codex mcp list
# Should show "holiday-bingo-orchestrator"
```

**Copilot:**
```bash
# Check MCP config is loaded
copilot --additional-mcp-config '.ai-orchestration/copilot-mcp-config.json' --help
```

### Issue: Tests Failing

```bash
# Run tests with verbose output
go test ./pkg/... -v

# Check specific module
go test ./pkg/unsplash -v
go test ./pkg/gallery -v
go test ./pkg/pdfgen -v
```

### Issue: Build Errors

```bash
# Clean and rebuild
go clean -cache
go mod tidy
go build ./...
```

## Emergency Procedures

### If Running Out of Time (T+70)

**Triage Mode:**
1. Identify minimum viable product (MVP)
2. Cut non-essential features
3. Focus on core game loop
4. Ensure compilable + testable state

**MVP Definition:**
- [ ] Backend: At least 2/3 modules working
- [ ] Frontend: Basic game display functional
- [ ] PDF: Can generate at least 1 card
- [ ] Tests: >80% coverage (degraded from 90%)

### If Critical Module Fails

**Fallback Plans:**
- Unsplash fails → Use only AI-generated images (40 in `/data/images/`)
- Gallery fails → Simple file system approach
- PDF fails → Generate HTML cards instead
- Frontend fails → CLI-based game host

## Configuration Files

### Codex Config: `.ai-orchestration/codex-config.toml`
- MCP server configuration
- Model selection (claude-sonnet-4.5)
- Sandbox permissions
- Shell environment

### Copilot Config: `.ai-orchestration/copilot-mcp-config.json`
- MCP server connection
- Tool permissions

### Jules Instructions: `.ai-orchestration/jules-orchestrator.md`
- Complete orchestration guide
- Decision-making authority
- Communication protocols
- Quality metrics

## Advanced Usage

### Custom Time Limit

```bash
# 120-minute sprint instead of 90
./launch-orchestration.sh 120
```

### Monitoring from Remote Machine

```bash
# SSH into server and monitor
ssh user@server
cd /path/to/holiday-bin_go
watch -n 10 'cat .ai-orchestration/status.json | jq'
```

### Post-Sprint Analysis

```bash
# View complete timeline
jq '.timeline' .ai-orchestration/status.json

# View all blockers (resolved and unresolved)
jq '.blockers' .ai-orchestration/status.json

# Calculate final statistics
jq '{
  totalTime: (.timeline[-1].timestamp | fromdateiso8601) - (.startTime | fromdateiso8601),
  modulesCompleted: [.modules[] | select(.complete)] | length,
  avgCoverage: ([.modules[] | .coverage] | add / length),
  blockersResolved: [.blockers[] | select(.resolved)] | length
}' .ai-orchestration/status.json
```

## Security Notes

- MCP server runs locally (STDIO transport only)
- No external network access required for coordination
- All agent communication goes through local MCP server
- Status file stores non-sensitive orchestration data
- Authentication credentials remain in respective CLI configs

## Performance Optimization

### Memory Efficiency
- MCP server uses minimal memory (<50MB)
- Status file kept small (JSON, <1MB)
- Streaming updates, no buffering

### Token Efficiency
- Structured prompts minimize token usage
- MCP tools provide concise status updates
- Agents report only critical changes

### Prompt Caching
- Orchestration instructions cached at agent startup
- Task files referenced by path, not content
- Status updates use structured JSON

## Support & Resources

- **Documentation:** This file + individual task files
- **MCP Server:** `.ai-orchestration/mcp-server/index.js`
- **Status Tracking:** `.ai-orchestration/status.json`
- **Launch Scripts:** `launch-orchestration.{ps1,sh}`

## License

MIT License - See LICENSE file in project root

---

**Ready to orchestrate? Run the launch script and let's build something amazing! 🚀**

```bash
# Windows
.\.ai-orchestration\launch-orchestration.ps1

# Linux/Mac
./.ai-orchestration/launch-orchestration.sh
```
