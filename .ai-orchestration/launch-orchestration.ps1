# Holiday Bingo - Multi-Agent Orchestration Launcher (Windows PowerShell)
# This script launches all AI agents in coordinated fashion

param(
    [int]$TimeLimit = 90  # Sprint time limit in minutes
)

Write-Host "================================================" -ForegroundColor Cyan
Write-Host "  HOLIDAY BINGO - AI ORCHESTRATION LAUNCHER" -ForegroundColor Cyan
Write-Host "================================================" -ForegroundColor Cyan
Write-Host ""

# Step 1: Verify all tools are installed
Write-Host "[1/6] Verifying tool installations..." -ForegroundColor Yellow

$tools = @{
    "codex" = $false
    "copilot" = $false
    "jules" = $false
    "node" = $false
    "go" = $false
}

foreach ($tool in $tools.Keys) {
    if (Get-Command $tool -ErrorAction SilentlyContinue) {
        $tools[$tool] = $true
        Write-Host "  ✓ $tool found" -ForegroundColor Green
    } else {
        Write-Host "  ✗ $tool NOT FOUND" -ForegroundColor Red
        $tools[$tool] = $false
    }
}

$allToolsInstalled = ($tools.Values | Where-Object { $_ -eq $false }).Count -eq 0

if (-not $allToolsInstalled) {
    Write-Host ""
    Write-Host "ERROR: Not all required tools are installed!" -ForegroundColor Red
    Write-Host "Please install missing tools and try again." -ForegroundColor Red
    exit 1
}

Write-Host ""

# Step 2: Install MCP server dependencies
Write-Host "[2/6] Installing MCP server dependencies..." -ForegroundColor Yellow

Push-Location .ai-orchestration/mcp-server
npm install --silent
if ($LASTEXITCODE -ne 0) {
    Write-Host "ERROR: Failed to install MCP server dependencies" -ForegroundColor Red
    Pop-Location
    exit 1
}
Pop-Location

Write-Host "  ✓ MCP server dependencies installed" -ForegroundColor Green
Write-Host ""

# Step 3: Initialize status tracking
Write-Host "[3/6] Initializing orchestration status..." -ForegroundColor Yellow

$statusFile = ".ai-orchestration/status.json"
$startTime = (Get-Date).ToString("yyyy-MM-ddTHH:mm:ss")

$initialStatus = @{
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
} | ConvertTo-Json -Depth 10

Set-Content -Path $statusFile -Value $initialStatus

Write-Host "  ✓ Status tracking initialized" -ForegroundColor Green
Write-Host "  ✓ Sprint timer started: $startTime" -ForegroundColor Green
Write-Host "  ✓ Time limit: $TimeLimit minutes" -ForegroundColor Green
Write-Host ""

# Step 4: Launch agents in separate terminals
Write-Host "[4/6] Launching AI agents..." -ForegroundColor Yellow

# Terminal 1: Jules Orchestrator (Primary Controller)
Write-Host "  → Launching Jules (Orchestrator)..." -ForegroundColor Cyan
Start-Process powershell -ArgumentList "-NoExit", "-Command", @"
    `$host.ui.RawUI.WindowTitle = 'Jules - Orchestrator'
    Write-Host '=====================================' -ForegroundColor Magenta
    Write-Host '  JULES - PRIMARY ORCHESTRATOR' -ForegroundColor Magenta
    Write-Host '=====================================' -ForegroundColor Magenta
    Write-Host ''
    Write-Host 'Mission: Coordinate all agents and ensure quality' -ForegroundColor Yellow
    Write-Host 'Reading instructions from: .ai-orchestration/jules-orchestrator.md' -ForegroundColor Yellow
    Write-Host ''
    Write-Host 'Initializing Jules session...' -ForegroundColor Cyan
    cd '$PWD'
    `$content = Get-Content '.ai-orchestration/jules-orchestrator.md' -Raw
    Write-Host ''
    Write-Host 'Starting orchestration with command:' -ForegroundColor Green
    Write-Host 'jules new \"Act as primary orchestrator following jules-orchestrator.md\" --watch' -ForegroundColor White
    Write-Host ''
    Write-Host 'Press ENTER to start Jules orchestration...' -ForegroundColor Yellow
    Read-Host
    jules new 'Act as primary orchestrator for Holiday Bingo sprint following .ai-orchestration/jules-orchestrator.md instructions. Monitor all agents, coordinate handoffs, ensure >90% test coverage, and deliver working product in 90 minutes.'
"@

Start-Sleep -Seconds 2

# Terminal 2: Codex (Backend Heavy Lifting)
Write-Host "  → Launching Codex (Backend Developer)..." -ForegroundColor Cyan
Start-Process powershell -ArgumentList "-NoExit", "-Command", @"
    `$host.ui.RawUI.WindowTitle = 'Codex - Backend Developer'
    Write-Host '=====================================' -ForegroundColor Blue
    Write-Host '  CODEX - BACKEND HEAVY LIFTING' -ForegroundColor Blue
    Write-Host '=====================================' -ForegroundColor Blue
    Write-Host ''
    Write-Host 'Mission: Build pkg/unsplash, pkg/gallery, pkg/pdfgen' -ForegroundColor Yellow
    Write-Host 'Requirements: >90% test coverage, all tests passing' -ForegroundColor Yellow
    Write-Host 'Time: 60 minutes' -ForegroundColor Yellow
    Write-Host ''
    cd '$PWD'
    Write-Host 'Reading tasks from: .ai-orchestration/claude-tasks.md' -ForegroundColor Cyan
    Write-Host ''
    Write-Host 'Press ENTER to start Codex...' -ForegroundColor Yellow
    Read-Host
    codex -c config='.ai-orchestration/codex-config.toml' 'Complete the three backend modules (unsplash, gallery, pdfgen) following .ai-orchestration/claude-tasks.md. Ensure >90% test coverage, all tests pass, and PDF file sizes <100KB per page. Work methodically: 1) Unsplash (15min), 2) Gallery (20min), 3) PDF (25min). Use the MCP orchestration server to report progress.'
"@

Start-Sleep -Seconds 2

# Terminal 3: Copilot (Frontend & Integration)
Write-Host "  → Launching Copilot (Frontend Developer)..." -ForegroundColor Cyan
Start-Process powershell -ArgumentList "-NoExit", "-Command", @"
    `$host.ui.RawUI.WindowTitle = 'Copilot - Frontend Developer'
    Write-Host '=====================================' -ForegroundColor Green
    Write-Host '  COPILOT - FRONTEND & WAILS' -ForegroundColor Green
    Write-Host '=====================================' -ForegroundColor Green
    Write-Host ''
    Write-Host 'Mission: Build React components + Wails integration' -ForegroundColor Yellow
    Write-Host 'Components: GameDisplay, Settings, GameSetup panels' -ForegroundColor Yellow
    Write-Host 'Time: 45 minutes' -ForegroundColor Yellow
    Write-Host ''
    cd '$PWD'
    Write-Host 'Reading tasks from: .ai-orchestration/copilot-tasks.md' -ForegroundColor Cyan
    Write-Host ''
    Write-Host 'Press ENTER to start Copilot...' -ForegroundColor Yellow
    Read-Host
    copilot --additional-mcp-config '.ai-orchestration/copilot-mcp-config.json' -i 'Build the React frontend and Wails integration following .ai-orchestration/copilot-tasks.md. Create GameDisplay, SettingsPanel, and GameSetupPanel components. Integrate with Go backend. Use MCP orchestration server to report progress.'
"@

Start-Sleep -Seconds 2

# Terminal 4: Test Monitor (Continuous Testing)
Write-Host "  → Launching Test Monitor..." -ForegroundColor Cyan
Start-Process powershell -ArgumentList "-NoExit", "-Command", @"
    `$host.ui.RawUI.WindowTitle = 'Test Monitor'
    Write-Host '=====================================' -ForegroundColor Yellow
    Write-Host '  CONTINUOUS TEST MONITORING' -ForegroundColor Yellow
    Write-Host '=====================================' -ForegroundColor Yellow
    Write-Host ''
    cd '$PWD'
    Write-Host 'Running continuous tests every 30 seconds...' -ForegroundColor Cyan
    Write-Host ''
    while (`$true) {
        `$timestamp = Get-Date -Format 'HH:mm:ss'
        Write-Host ''
        Write-Host '[`$timestamp] Running tests...' -ForegroundColor Cyan
        go test ./pkg/... -cover -short
        Start-Sleep -Seconds 30
    }
"@

Start-Sleep -Seconds 2

# Terminal 5: Progress Dashboard
Write-Host "  → Launching Progress Dashboard..." -ForegroundColor Cyan
Start-Process powershell -ArgumentList "-NoExit", "-Command", @"
    `$host.ui.RawUI.WindowTitle = 'Progress Dashboard'
    Write-Host '=====================================' -ForegroundColor Magenta
    Write-Host '  ORCHESTRATION DASHBOARD' -ForegroundColor Magenta
    Write-Host '=====================================' -ForegroundColor Magenta
    Write-Host ''
    cd '$PWD'
    while (`$true) {
        Clear-Host
        Write-Host '=====================================' -ForegroundColor Magenta
        Write-Host '  HOLIDAY BINGO - PROGRESS DASHBOARD' -ForegroundColor Magenta
        Write-Host '=====================================' -ForegroundColor Magenta
        Write-Host ''

        `$status = Get-Content '.ai-orchestration/status.json' | ConvertFrom-Json
        `$startTime = [DateTime]::Parse(`$status.startTime)
        `$elapsed = ((Get-Date) - `$startTime).TotalMinutes
        `$remaining = $TimeLimit - `$elapsed

        Write-Host 'TIME:' -ForegroundColor Yellow
        Write-Host \"  Elapsed: `$([Math]::Floor(`$elapsed)) minutes\" -ForegroundColor White
        Write-Host \"  Remaining: `$([Math]::Floor(`$remaining)) minutes\" -ForegroundColor White

        if (`$remaining -lt 10) {
            Write-Host \"  STATUS: CRITICAL - TIME RUNNING OUT!\" -ForegroundColor Red
        } elseif (`$remaining -lt 30) {
            Write-Host \"  STATUS: Warning - Under 30 minutes\" -ForegroundColor Yellow
        } else {
            Write-Host \"  STATUS: On track\" -ForegroundColor Green
        }

        Write-Host ''
        Write-Host 'AGENTS:' -ForegroundColor Yellow
        Write-Host \"  Claude:  `$(`$status.agents.claude.status) - `$(`$status.agents.claude.currentTask)\" -ForegroundColor White
        Write-Host \"  Copilot: `$(`$status.agents.copilot.status) - `$(`$status.agents.copilot.currentTask)\" -ForegroundColor White
        Write-Host \"  Jules:   `$(`$status.agents.jules.status) - `$(`$status.agents.jules.currentTask)\" -ForegroundColor White

        Write-Host ''
        Write-Host 'MODULES:' -ForegroundColor Yellow
        Write-Host \"  Unsplash: `$(`$status.modules.unsplash.complete) (Coverage: `$(`$status.modules.unsplash.coverage)%)\" -ForegroundColor White
        Write-Host \"  Gallery:  `$(`$status.modules.gallery.complete) (Coverage: `$(`$status.modules.gallery.coverage)%)\" -ForegroundColor White
        Write-Host \"  PDF Gen:  `$(`$status.modules.pdfgen.complete) (Coverage: `$(`$status.modules.pdfgen.coverage)%)\" -ForegroundColor White
        Write-Host \"  Frontend: `$(`$status.modules.frontend.buildStatus)\" -ForegroundColor White

        Write-Host ''
        Write-Host 'BLOCKERS:' -ForegroundColor Yellow
        `$activeBlockers = `$status.blockers | Where-Object { -not `$_.resolved }
        if (`$activeBlockers.Count -eq 0) {
            Write-Host '  None ✓' -ForegroundColor Green
        } else {
            foreach (`$blocker in `$activeBlockers) {
                Write-Host \"  #`$(`$blocker.id): `$(`$blocker.description) (`$(`$blocker.severity))\" -ForegroundColor Red
            }
        }

        Start-Sleep -Seconds 15
    }
"@

Write-Host "  ✓ All agents launched!" -ForegroundColor Green
Write-Host ""

# Step 5: Show summary
Write-Host "[5/6] Orchestration Summary" -ForegroundColor Yellow
Write-Host "  → Jules (Orchestrator) - Terminal 1" -ForegroundColor Magenta
Write-Host "  → Codex (Backend) - Terminal 2" -ForegroundColor Blue
Write-Host "  → Copilot (Frontend) - Terminal 3" -ForegroundColor Green
Write-Host "  → Test Monitor - Terminal 4" -ForegroundColor Yellow
Write-Host "  → Progress Dashboard - Terminal 5 (this stays open)" -ForegroundColor Magenta
Write-Host ""

# Step 6: Final instructions
Write-Host "[6/6] Orchestration Active!" -ForegroundColor Green
Write-Host ""
Write-Host "================================================" -ForegroundColor Cyan
Write-Host "  THE 90-MINUTE SPRINT HAS BEGUN!" -ForegroundColor Cyan
Write-Host "  Deadline: " -NoNewline
Write-Host (Get-Date).AddMinutes($TimeLimit).ToString("HH:mm:ss") -ForegroundColor Red
Write-Host "================================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Monitor progress in Terminal 5 (Progress Dashboard)" -ForegroundColor Yellow
Write-Host "Check status file: .ai-orchestration/status.json" -ForegroundColor Yellow
Write-Host ""
Write-Host "Good luck! 🚀" -ForegroundColor Green
Write-Host ""

# Keep this terminal open
Write-Host "Press Ctrl+C to stop orchestration..." -ForegroundColor Gray
while ($true) {
    Start-Sleep -Seconds 60
}
