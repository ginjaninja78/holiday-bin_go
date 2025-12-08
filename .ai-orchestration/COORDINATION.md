# AI Team Coordination

**Mission:** Complete Holiday Bingo in 90 minutes
**Start Time:** When user gives the go signal
**Status:** READY TO LAUNCH

---

## Team Roster

### 🤖 Claude Code Desktop
**Role:** Backend Heavy Lifting
**Tasks:** Unsplash, Gallery, PDF modules
**Time:** 60 minutes
**Instructions:** `.ai-orchestration/CLAUDE-START-HERE.md`
**Prompt:** `.ai-orchestration/PROMPT-FOR-CLAUDE.txt`

### 🔧 GitHub Copilot  
**Role:** Frontend & Integration
**Tasks:** React components, Wails binding
**Time:** 45 minutes
**Instructions:** `.ai-orchestration/copilot-tasks.md`

### 🧪 Jules CLI
**Role:** Continuous Testing
**Tasks:** Run tests, validate coverage, quality checks
**Time:** Continuous (parallel)

### 🎯 Codex CLI
**Role:** Code Review & Optimization
**Tasks:** Review code quality, suggest improvements
**Time:** As needed (parallel)

### 🎨 Manus (Me)
**Role:** Coordination & Final Assembly
**Tasks:** Monitor, integrate, deploy
**Time:** Full 90 minutes

---

## Communication Protocol

### Status Updates
- Every 15 minutes, each AI reports progress
- User monitors via terminal windows
- Blockers escalated immediately

### Handoff Points
- **T+60:** Claude finishes backend → Copilot integrates
- **T+75:** All modules merged → Final testing
- **T+85:** Build Windows executable
- **T+90:** DELIVERY

### File Coordination
- **Claude:** Works in `pkg/unsplash/`, `pkg/gallery/`, `pkg/pdfgen/`
- **Copilot:** Works in `cmd/main.go`, `frontend/`
- **No file conflicts** - different directories

---

## Launch Sequence

### User runs:

**Terminal 1: Claude Code**
```powershell
cd holiday-bin_go
# Open in Claude Code Desktop
# Paste prompt from: .ai-orchestration/PROMPT-FOR-CLAUDE.txt
```

**Terminal 2: GitHub Copilot** (if available)
```powershell
cd holiday-bin_go
gh copilot suggest "Build React frontend per .ai-orchestration/copilot-tasks.md"
```

**Terminal 3: Jules Testing** (if available)
```powershell
cd holiday-bin_go
jules test --watch --coverage-min=90
```

**Terminal 4: Monitor**
```powershell
cd holiday-bin_go
# Watch for file changes
git status --short
```

---

## Progress Tracking

### Checkpoints

**T+15 min:**
- ✅ pkg/unsplash/unsplash.go exists
- ✅ pkg/unsplash/unsplash_test.go passes
- ✅ Coverage >90%

**T+35 min:**
- ✅ pkg/gallery/gallery.go exists
- ✅ pkg/gallery/gallery_test.go passes
- ✅ Coverage >90%

**T+45 min:**
- ✅ frontend/src/components/ has React components
- ✅ cmd/main.go has Wails bindings

**T+60 min:**
- ✅ pkg/pdfgen/pdfgen.go exists
- ✅ pkg/pdfgen/pdfgen_test.go passes
- ✅ Coverage >90%
- ✅ All backend modules complete

**T+75 min:**
- ✅ Frontend integrated with backend
- ✅ All tests passing
- ✅ wails dev runs successfully

**T+85 min:**
- ✅ wails build completes
- ✅ Windows .exe generated
- ✅ Smoke tests pass

**T+90 min:**
- ✅ GAME PLAYABLE
- ✅ DELIVERY COMPLETE

---

## Emergency Procedures

### If Claude falls behind:
1. User manually implements from `.ai-orchestration/claude-tasks.md`
2. Or reduce scope (skip Unsplash, use existing 40 images)

### If Copilot unavailable:
1. User manually builds frontend from `.ai-orchestration/copilot-tasks.md`
2. Or use minimal CLI interface instead of GUI

### If Wails build fails:
1. Fall back to web version (existing holiday-bingo project)
2. Or build Go CLI tool instead

---

## Success Metrics

**Must Have:**
- ✅ All modules implemented
- ✅ All tests passing (>90% coverage)
- ✅ Application runs
- ✅ Can play game end-to-end

**Nice to Have:**
- Gallery management fully optimized
- All UI polish complete
- PDF compression perfect
- Error handling comprehensive

---

## Current Status

- ✅ Code pushed to GitHub
- ✅ AI orchestration files created
- ✅ Instructions prepared
- ⏳ Waiting for user to launch AI team

**READY TO START!** ⏱️
