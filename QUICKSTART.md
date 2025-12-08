# Holiday Bingo - 90 Minute Sprint QUICKSTART

**Repository:** https://github.com/ginjaninja78/holiday-bin_go
**Status:** ✅ Code pushed, AI orchestration ready
**Timer:** ⏱️ 90 MINUTES STARTS NOW

---

## Step 1: Clone Repository (1 min)

```powershell
cd C:\Users\ginja\Documents
git clone https://github.com/ginjaninja78/holiday-bin_go.git
cd holiday-bin_go
```

---

## Step 2: Install Dependencies (5 min)

```powershell
# Install Go dependencies
go mod download

# Install Node.js dependencies (if using Wails frontend)
cd frontend
npm install
cd ..

# Install Wails CLI (if not installed)
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

---

## Step 3: Launch AI Team (2 min)

Open **4 separate PowerShell/Terminal windows**:

### Terminal 1: Claude Code
```powershell
cd holiday-bin_go
# Open in Claude Code Desktop
code . --wait
# Or if Claude Code CLI is available:
claude-code --task-file=".ai-orchestration/claude-tasks.md"
```

**Claude's Tasks:**
- Build Unsplash API client (15 min)
- Build Gallery management (20 min)
- Build PDF generation (25 min)

---

### Terminal 2: GitHub Copilot
```powershell
cd holiday-bin_go

# If you have gh copilot extension:
gh copilot suggest "Build React frontend and Wails integration per .ai-orchestration/copilot-tasks.md"

# OR open in VS Code with Copilot:
code .
# Then use Copilot Chat: "@workspace Build frontend per .ai-orchestration/copilot-tasks.md"
```

**Copilot's Tasks:**
- Build React components (25 min)
- Wails integration (10 min)
- Frontend pages (10 min)

---

### Terminal 3: Testing & Monitoring
```powershell
cd holiday-bin_go

# Watch tests continuously
$env:GOFLAGS="-v"
while ($true) {
    Clear-Host
    Write-Host "=== Test Run $(Get-Date -Format 'HH:mm:ss') ===" -ForegroundColor Green
    go test ./pkg/... -cover
    Start-Sleep -Seconds 30
}
```

---

### Terminal 4: Build Monitor
```powershell
cd holiday-bin_go

# Monitor build status
while ($true) {
    Clear-Host
    Write-Host "=== Build Status $(Get-Date -Format 'HH:mm:ss') ===" -ForegroundColor Cyan
    git status --short
    Write-Host "`n=== Module Status ===" -ForegroundColor Cyan
    if (Test-Path "pkg/unsplash/unsplash.go") { Write-Host "✅ Unsplash" -ForegroundColor Green } else { Write-Host "⏳ Unsplash" -ForegroundColor Yellow }
    if (Test-Path "pkg/gallery/gallery.go") { Write-Host "✅ Gallery" -ForegroundColor Green } else { Write-Host "⏳ Gallery" -ForegroundColor Yellow }
    if (Test-Path "pkg/pdfgen/pdfgen.go") { Write-Host "✅ PDFGen" -ForegroundColor Green } else { Write-Host "⏳ PDFGen" -ForegroundColor Yellow }
    if (Test-Path "cmd/main.go") { Write-Host "✅ Main App" -ForegroundColor Green } else { Write-Host "⏳ Main App" -ForegroundColor Yellow }
    if (Test-Path "frontend/src/App.tsx") { Write-Host "✅ Frontend" -ForegroundColor Green } else { Write-Host "⏳ Frontend" -ForegroundColor Yellow }
    Start-Sleep -Seconds 30
}
```

---

## Step 4: Manual Tasks (While AI Works)

### 4.1 Get Unsplash API Key
1. Go to: https://unsplash.com/developers
2. Create an app
3. Copy your Access Key
4. Save it for later (you'll enter it in the app settings)

### 4.2 Monitor Progress
- Check `.ai-orchestration/MASTER-PLAN.md` for timeline
- Watch Terminal 3 for test results
- Watch Terminal 4 for module completion

---

## Step 5: Integration (After 60 min)

Once AI team completes their modules:

```powershell
# Run all tests
go test ./... -v -cover

# Build the application
wails build

# Executable will be at:
# build/bin/holiday-bin_go.exe
```

---

## Step 6: First Run (After 80 min)

```powershell
# Run the app
.\build\bin\holiday-bin_go.exe

# OR in development mode:
wails dev
```

**In the app:**
1. Click "Settings"
2. Enter your Unsplash API key
3. Configure search tags: `winter, holiday, festive, snow`
4. Click "Save"

5. Click "Game Setup"
6. Set number of games: 1
7. Set number of players: 10
8. Select winning patterns
9. Click "Generate PDFs"

10. Start playing!

---

## Troubleshooting

### If Claude Code is slow:
```powershell
# Manually implement modules using the task files as guides
# See: .ai-orchestration/claude-tasks.md
```

### If Wails build fails:
```powershell
# Check Wails installation
wails doctor

# Reinstall if needed
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

### If tests fail:
```powershell
# Run specific module tests
go test ./pkg/cardgen -v
go test ./pkg/gameengine -v

# Check coverage
go test ./pkg/... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

---

## Timeline Checkpoints

- **T+15 min:** Unsplash module should be complete
- **T+35 min:** Gallery module should be complete
- **T+45 min:** React components should be rendering
- **T+60 min:** PDF generation should be working
- **T+75 min:** Full integration complete
- **T+85 min:** Windows build ready
- **T+90 min:** GAME PLAYABLE!

---

## Success Criteria

✅ All modules implemented
✅ All tests passing (>90% coverage)
✅ Wails app compiles
✅ Windows .exe runs
✅ Can generate PDFs
✅ Can play game end-to-end

---

## Emergency Contacts

- **GitHub Issues:** https://github.com/ginjaninja78/holiday-bin_go/issues
- **AI Orchestration:** See `.ai-orchestration/MASTER-PLAN.md`
- **Module Docs:** See `pkg/*/README.md`

---

**GOOD LUCK! 🚀**

**Timer started:** NOW
**Deadline:** +90 minutes
