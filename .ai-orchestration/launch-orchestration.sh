#!/bin/bash

# Holiday Bingo - Multi-Agent Orchestration Launcher (Linux/Mac)
# This script launches all AI agents in coordinated fashion

TIME_LIMIT=${1:-90}  # Sprint time limit in minutes (default: 90)

echo "================================================"
echo "  HOLIDAY BINGO - AI ORCHESTRATION LAUNCHER"
echo "================================================"
echo ""

# Step 1: Verify all tools are installed
echo "[1/6] Verifying tool installations..."

declare -A tools=(
    ["codex"]=0
    ["copilot"]=0
    ["jules"]=0
    ["node"]=0
    ["go"]=0
)

all_tools_installed=true

for tool in "${!tools[@]}"; do
    if command -v "$tool" &> /dev/null; then
        echo "  ✓ $tool found"
        tools[$tool]=1
    else
        echo "  ✗ $tool NOT FOUND"
        tools[$tool]=0
        all_tools_installed=false
    fi
done

if [ "$all_tools_installed" = false ]; then
    echo ""
    echo "ERROR: Not all required tools are installed!"
    echo "Please install missing tools and try again."
    exit 1
fi

echo ""

# Step 2: Install MCP server dependencies
echo "[2/6] Installing MCP server dependencies..."

cd .ai-orchestration/mcp-server || exit 1
npm install --silent
if [ $? -ne 0 ]; then
    echo "ERROR: Failed to install MCP server dependencies"
    exit 1
fi
cd ../..

echo "  ✓ MCP server dependencies installed"
echo ""

# Step 3: Initialize status tracking
echo "[3/6] Initializing orchestration status..."

STATUS_FILE=".ai-orchestration/status.json"
START_TIME=$(date -Iseconds)

cat > "$STATUS_FILE" <<EOF
{
  "startTime": "$START_TIME",
  "timeLimit": $TIME_LIMIT,
  "agents": {
    "claude": { "status": "pending", "currentTask": null, "progress": 0 },
    "copilot": { "status": "pending", "currentTask": null, "progress": 0 },
    "jules": { "status": "initializing", "currentTask": "orchestrating", "progress": 0 }
  },
  "modules": {
    "unsplash": { "complete": false, "coverage": 0, "testsPassing": false },
    "gallery": { "complete": false, "coverage": 0, "testsPassing": false },
    "pdfgen": { "complete": false, "coverage": 0, "testsPassing": false },
    "frontend": { "complete": false, "componentCount": 0, "buildStatus": "pending" }
  },
  "timeline": [],
  "blockers": []
}
EOF

echo "  ✓ Status tracking initialized"
echo "  ✓ Sprint timer started: $START_TIME"
echo "  ✓ Time limit: $TIME_LIMIT minutes"
echo ""

# Step 4: Launch agents in separate terminals
echo "[4/6] Launching AI agents..."

# Detect terminal emulator
if command -v gnome-terminal &> /dev/null; then
    TERM_CMD="gnome-terminal --"
elif command -v konsole &> /dev/null; then
    TERM_CMD="konsole -e"
elif command -v xterm &> /dev/null; then
    TERM_CMD="xterm -e"
else
    echo "WARNING: No supported terminal emulator found. Using tmux instead."
    TERM_CMD="tmux new-window"
fi

# Terminal 1: Jules Orchestrator
echo "  → Launching Jules (Orchestrator)..."
$TERM_CMD bash -c '
    echo "====================================="
    echo "  JULES - PRIMARY ORCHESTRATOR"
    echo "====================================="
    echo ""
    echo "Mission: Coordinate all agents and ensure quality"
    echo "Reading instructions from: .ai-orchestration/jules-orchestrator.md"
    echo ""
    echo "Press ENTER to start Jules orchestration..."
    read
    jules new "Act as primary orchestrator for Holiday Bingo sprint following .ai-orchestration/jules-orchestrator.md instructions. Monitor all agents, coordinate handoffs, ensure >90% test coverage, and deliver working product in 90 minutes."
    exec bash
' &

sleep 2

# Terminal 2: Codex (Backend)
echo "  → Launching Codex (Backend Developer)..."
$TERM_CMD bash -c "
    echo '====================================='
    echo '  CODEX - BACKEND HEAVY LIFTING'
    echo '====================================='
    echo ''
    echo 'Mission: Build pkg/unsplash, pkg/gallery, pkg/pdfgen'
    echo 'Requirements: >90% test coverage, all tests passing'
    echo 'Time: 60 minutes'
    echo ''
    echo 'Press ENTER to start Codex...'
    read
    codex -c config='$(pwd)/.ai-orchestration/codex-config.toml' 'Complete the three backend modules (unsplash, gallery, pdfgen) following .ai-orchestration/claude-tasks.md. Ensure >90% test coverage, all tests pass, and PDF file sizes <100KB per page.'
    exec bash
" &

sleep 2

# Terminal 3: Copilot (Frontend)
echo "  → Launching Copilot (Frontend Developer)..."
$TERM_CMD bash -c "
    echo '====================================='
    echo '  COPILOT - FRONTEND & WAILS'
    echo '====================================='
    echo ''
    echo 'Mission: Build React components + Wails integration'
    echo 'Time: 45 minutes'
    echo ''
    echo 'Press ENTER to start Copilot...'
    read
    copilot --additional-mcp-config '$(pwd)/.ai-orchestration/copilot-mcp-config.json' -i 'Build the React frontend and Wails integration following .ai-orchestration/copilot-tasks.md.'
    exec bash
" &

sleep 2

# Terminal 4: Test Monitor
echo "  → Launching Test Monitor..."
$TERM_CMD bash -c '
    echo "====================================="
    echo "  CONTINUOUS TEST MONITORING"
    echo "====================================="
    echo ""
    while true; do
        timestamp=$(date +"%H:%M:%S")
        echo ""
        echo "[$timestamp] Running tests..."
        go test ./pkg/... -cover -short
        sleep 30
    done
' &

sleep 2

# Terminal 5: Progress Dashboard
echo "  → Launching Progress Dashboard..."
$TERM_CMD bash -c "
    echo '====================================='
    echo '  ORCHESTRATION DASHBOARD'
    echo '====================================='
    echo ''
    while true; do
        clear
        echo '====================================='
        echo '  HOLIDAY BINGO - PROGRESS DASHBOARD'
        echo '====================================='
        echo ''

        # Calculate time
        start_time=\$(jq -r '.startTime' .ai-orchestration/status.json)
        elapsed=\$(( (\$(date +%s) - \$(date -d \"\$start_time\" +%s)) / 60 ))
        remaining=\$(( $TIME_LIMIT - \$elapsed ))

        echo \"TIME:\"
        echo \"  Elapsed: \$elapsed minutes\"
        echo \"  Remaining: \$remaining minutes\"

        if [ \$remaining -lt 10 ]; then
            echo \"  STATUS: CRITICAL - TIME RUNNING OUT!\"
        elif [ \$remaining -lt 30 ]; then
            echo \"  STATUS: Warning - Under 30 minutes\"
        else
            echo \"  STATUS: On track\"
        fi

        echo \"\"
        echo \"AGENTS:\"
        jq -r '.agents | to_entries[] | \"  \\(.key): \\(.value.status) - \\(.value.currentTask // \"idle\")\"' .ai-orchestration/status.json

        echo \"\"
        echo \"MODULES:\"
        jq -r '.modules | to_entries[] | \"  \\(.key): Complete=\\(.value.complete) Coverage=\\(.value.coverage)%\"' .ai-orchestration/status.json

        echo \"\"
        echo \"BLOCKERS:\"
        blocker_count=\$(jq '[.blockers[] | select(.resolved == false)] | length' .ai-orchestration/status.json)
        if [ \$blocker_count -eq 0 ]; then
            echo \"  None ✓\"
        else
            jq -r '.blockers[] | select(.resolved == false) | \"  #\\(.id): \\(.description) (\\(.severity))\"' .ai-orchestration/status.json
        fi

        sleep 15
    done
" &

echo "  ✓ All agents launched!"
echo ""

# Step 5: Show summary
echo "[5/6] Orchestration Summary"
echo "  → Jules (Orchestrator) - Terminal 1"
echo "  → Codex (Backend) - Terminal 2"
echo "  → Copilot (Frontend) - Terminal 3"
echo "  → Test Monitor - Terminal 4"
echo "  → Progress Dashboard - Terminal 5"
echo ""

# Step 6: Final instructions
echo "[6/6] Orchestration Active!"
echo ""
echo "================================================"
echo "  THE 90-MINUTE SPRINT HAS BEGUN!"
DEADLINE=$(date -d "+${TIME_LIMIT} minutes" +"%H:%M:%S")
echo "  Deadline: $DEADLINE"
echo "================================================"
echo ""
echo "Monitor progress in the Progress Dashboard terminal"
echo "Check status file: .ai-orchestration/status.json"
echo ""
echo "Good luck! 🚀"
echo ""
echo "Press Ctrl+C to stop orchestration..."

# Keep script running
while true; do
    sleep 60
done
