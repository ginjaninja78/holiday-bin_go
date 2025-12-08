# Holiday Bingo - Simple Orchestration Launcher
# Clean version without Unicode characters

param(
    [int]$TimeLimit = 90
)

Write-Host "================================================" -ForegroundColor Cyan
Write-Host "  HOLIDAY BINGO - AI ORCHESTRATION LAUNCHER" -ForegroundColor Cyan
Write-Host "================================================" -ForegroundColor Cyan
Write-Host ""

# Step 1: Verify tools
Write-Host "[1/4] Verifying tool installations..." -ForegroundColor Yellow

$tools = @("codex", "copilot", "jules", "node", "go")
$allFound = $true

foreach ($tool in $tools) {
    if (Get-Command $tool -ErrorAction SilentlyContinue) {
        Write-Host "  [OK] $tool found" -ForegroundColor Green
    } else {
        Write-Host "  [MISSING] $tool NOT FOUND" -ForegroundColor Red
        $allFound = $false
    }
}

if (-not $allFound) {
    Write-Host ""
    Write-Host "ERROR: Not all required tools are installed!" -ForegroundColor Red
    exit 1
}

Write-Host ""

# Step 2: Install MCP dependencies
Write-Host "[2/4] Installing MCP server dependencies..." -ForegroundColor Yellow

Push-Location .ai-orchestration/mcp-server
npm install --silent 2>&1 | Out-Null
Pop-Location

Write-Host "  [OK] MCP server dependencies installed" -ForegroundColor Green
Write-Host ""

# Step 3: Initialize status
Write-Host "[3/4] Initializing orchestration status..." -ForegroundColor Yellow

$statusFile = ".ai-orchestration/status.json"
$startTime = (Get-Date).ToString("yyyy-MM-ddTHH:mm:ss")

$status = @{
    startTime = $startTime
    timeLimit = $TimeLimit
    agents = @{
        claude = @{ status = "pending"; currentTask = $null; progress = 0 }
        copilot = @{ status = "pending"; currentTask = $null; progress = 0 }
        jules = @{ status = "initializing"; currentTask = "orchestrating"; progress = 0 }
    }
    modules = @{
        unsplash = @{ complete = $false; coverage = 0; testsPassing = $false }
        gallery = @{ complete = $false; coverage = 0; testsPassing = $false }
        pdfgen = @{ complete = $false; coverage = 0; testsPassing = $false }
        frontend = @{ complete = $false; componentCount = 0; buildStatus = "pending" }
    }
    timeline = @()
    blockers = @()
}

$status | ConvertTo-Json -Depth 10 | Out-File $statusFile -Encoding UTF8

Write-Host "  [OK] Status tracking initialized" -ForegroundColor Green
Write-Host "  [OK] Sprint timer started: $startTime" -ForegroundColor Green
Write-Host ""

# Step 4: Launch agents
Write-Host "[4/4] Launching AI agents..." -ForegroundColor Yellow
Write-Host ""

$projectPath = $PWD.Path

# Launch Jules (Orchestrator)
Write-Host "  Launching Jules (Orchestrator)..." -ForegroundColor Cyan
Start-Process powershell -ArgumentList @(
    "-NoExit",
    "-Command",
    "Set-Location '$projectPath'; `$host.ui.RawUI.WindowTitle = 'Jules - Orchestrator'; Write-Host '=====================================' -ForegroundColor Magenta; Write-Host '  JULES - PRIMARY ORCHESTRATOR' -ForegroundColor Magenta; Write-Host '=====================================' -ForegroundColor Magenta; Write-Host ''; Write-Host 'Press ENTER to start Jules...' -ForegroundColor Yellow; Read-Host; jules new 'Act as primary orchestrator for Holiday Bingo sprint following .ai-orchestration/jules-orchestrator.md'"
)

Start-Sleep -Seconds 2

# Launch Codex (Backend)
Write-Host "  Launching Codex (Backend Developer)..." -ForegroundColor Cyan
Start-Process powershell -ArgumentList @(
    "-NoExit",
    "-Command",
    "Set-Location '$projectPath'; `$host.ui.RawUI.WindowTitle = 'Codex - Backend'; Write-Host '=====================================' -ForegroundColor Blue; Write-Host '  CODEX - BACKEND DEVELOPMENT' -ForegroundColor Blue; Write-Host '=====================================' -ForegroundColor Blue; Write-Host ''; Write-Host 'Press ENTER to start Codex...' -ForegroundColor Yellow; Read-Host; codex 'Complete the three backend modules (unsplash, gallery, pdfgen) following .ai-orchestration/claude-tasks.md'"
)

Start-Sleep -Seconds 2

# Launch Copilot (Frontend)
Write-Host "  Launching Copilot (Frontend Developer)..." -ForegroundColor Cyan
Start-Process powershell -ArgumentList @(
    "-NoExit",
    "-Command",
    "Set-Location '$projectPath'; `$host.ui.RawUI.WindowTitle = 'Copilot - Frontend'; Write-Host '=====================================' -ForegroundColor Green; Write-Host '  COPILOT - FRONTEND DEVELOPMENT' -ForegroundColor Green; Write-Host '=====================================' -ForegroundColor Green; Write-Host ''; Write-Host 'Press ENTER to start Copilot...' -ForegroundColor Yellow; Read-Host; copilot -i 'Build the React frontend and Wails integration following .ai-orchestration/copilot-tasks.md'"
)

Start-Sleep -Seconds 2

# Launch Test Monitor
Write-Host "  Launching Test Monitor..." -ForegroundColor Cyan
Start-Process powershell -ArgumentList @(
    "-NoExit",
    "-Command",
    "Set-Location '$projectPath'; `$host.ui.RawUI.WindowTitle = 'Test Monitor'; Write-Host '=====================================' -ForegroundColor Yellow; Write-Host '  CONTINUOUS TEST MONITORING' -ForegroundColor Yellow; Write-Host '=====================================' -ForegroundColor Yellow; Write-Host ''; while (`$true) { `$timestamp = Get-Date -Format 'HH:mm:ss'; Write-Host ''; Write-Host '[`$timestamp] Running tests...' -ForegroundColor Cyan; go test ./pkg/... -cover -short; Start-Sleep -Seconds 30 }"
)

Write-Host ""
Write-Host "  [OK] All agents launched!" -ForegroundColor Green
Write-Host ""

# Summary
Write-Host "================================================" -ForegroundColor Cyan
Write-Host "  ORCHESTRATION ACTIVE!" -ForegroundColor Cyan
Write-Host "  Deadline: $((Get-Date).AddMinutes($TimeLimit).ToString('HH:mm:ss'))" -ForegroundColor Yellow
Write-Host "================================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "4 terminal windows opened:" -ForegroundColor Yellow
Write-Host "  1. Jules (Orchestrator)" -ForegroundColor Magenta
Write-Host "  2. Codex (Backend)" -ForegroundColor Blue
Write-Host "  3. Copilot (Frontend)" -ForegroundColor Green
Write-Host "  4. Test Monitor" -ForegroundColor Yellow
Write-Host ""
Write-Host "Monitor status file: .ai-orchestration/status.json" -ForegroundColor Cyan
Write-Host ""
Write-Host "Good luck! Press any key to close this launcher..." -ForegroundColor Gray
$null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")
