# AI Team Orchestration - 90 Minute Sprint

**Objective:** Complete working Holiday Bingo game in 90 minutes

**Start Time:** TBD (when code pushed to GitHub)
**Deadline:** +90 minutes
**Status:** READY TO LAUNCH

---

## Team Assignments

### 🤖 Claude Code (Desktop) - HEAVY LIFTING
**Time Allocation:** 60 minutes
**Priority:** CRITICAL PATH

**Tasks:**
1. **Unsplash API Client** (`pkg/unsplash/`) - 15 min
   - Rate limiting with exponential backoff
   - Concurrent image downloads (worker pool)
   - Image validation and error handling
   - Tests (>90% coverage)

2. **Gallery Management** (`pkg/gallery/`) - 20 min
   - SQLite database implementation
   - CRUD operations
   - LRU cache eviction (maintain 200 images)
   - Refresh logic (replace oldest 20)
   - Tests (>90% coverage)

3. **PDF Generation** (`pkg/pdfgen/`) - 25 min
   - Image compression pipeline (target <50KB per image)
   - 5x5 card layout with FREE center
   - Multi-page PDF generation
   - Batch processing with progress reporting
   - Tests (>90% coverage)

**Command to start:**
```bash
cd holiday-bin_go
claude-code --task="Complete pkg/unsplash, pkg/gallery, pkg/pdfgen modules per TODO.md" --test-first
```

---

### 🔧 GitHub Copilot (CLI) - UI & INTEGRATION
**Time Allocation:** 45 minutes
**Priority:** HIGH

**Tasks:**
1. **React Components** (`frontend/src/components/`) - 25 min
   - BingoCard, GameControls, ImageShelf
   - SettingsPanel, GameSetupPanel
   - PatternSelector, UnsplashPanel
   - GalleryEditor, PDFGenerator
   - ErrorReporter

2. **Wails Integration** (`cmd/main.go`) - 10 min
   - App initialization
   - Go function bindings
   - Event system

3. **Frontend Pages** (`frontend/src/pages/`) - 10 min
   - Home, HostGame, Settings, GameSetup

**Command to start:**
```bash
gh copilot suggest "Build React frontend components and Wails integration per TODO.md"
```

---

### 🎯 Gemini - ORCHESTRATION & TESTING
**Time Allocation:** 30 minutes (parallel)
**Priority:** COORDINATION

**Tasks:**
1. **Monitor Progress** - Continuous
   - Track module completion
   - Identify blockers
   - Coordinate handoffs

2. **Integration Testing** - 15 min
   - Test module interactions
   - End-to-end workflow validation
   - Performance benchmarks

3. **Deployment Prep** - 15 min
   - Build configuration
   - Windows executable generation
   - Final validation

**Command to start:**
```bash
# Gemini CLI command (if available)
gemini orchestrate --plan=".ai-orchestration/MASTER-PLAN.md" --monitor
```

---

### 🧪 Jules (CLI) - QUALITY ASSURANCE
**Time Allocation:** 20 minutes (parallel)
**Priority:** VALIDATION

**Tasks:**
1. **Test Execution** - 10 min
   - Run all unit tests
   - Run integration tests
   - Generate coverage reports

2. **Code Quality** - 5 min
   - Lint checks
   - Security scans
   - Performance profiling

3. **Final Validation** - 5 min
   - Smoke tests
   - Windows build verification
   - Deployment checklist

**Command to start:**
```bash
jules test --comprehensive --coverage-min=90
```

---

### 🎨 Manus (Me) - COORDINATION & ASSEMBLY
**Time Allocation:** Full 90 minutes
**Priority:** ORCHESTRATION

**Tasks:**
1. **Push Code to GitHub** - 1 min (WAITING FOR PAT)
2. **Create Orchestration Files** - 5 min
3. **Monitor AI Team** - 60 min
4. **Integration & Bug Fixes** - 15 min
5. **Final Assembly** - 5 min
6. **Deployment** - 4 min

---

## Execution Timeline

### Phase 1: Kickoff (0-5 min)
- [x] Code pushed to GitHub
- [ ] AI team receives instructions
- [ ] All AIs start parallel work

### Phase 2: Parallel Development (5-65 min)
- [ ] Claude: Backend modules (Unsplash, Gallery, PDF)
- [ ] Copilot: Frontend components + Wails
- [ ] Gemini: Monitoring + coordination
- [ ] Jules: Continuous testing
- [ ] Manus: Oversight + integration

### Phase 3: Integration (65-80 min)
- [ ] Merge all modules
- [ ] Integration testing
- [ ] Bug fixes
- [ ] Performance optimization

### Phase 4: Deployment (80-90 min)
- [ ] Windows build
- [ ] Final validation
- [ ] Delivery to user

---

## Success Criteria

**Must Have (90 min deadline):**
- ✅ All modules implemented and tested (>90% coverage)
- ✅ Frontend UI functional
- ✅ Wails app compiles and runs on Windows
- ✅ Unsplash integration works
- ✅ PDF generation produces valid cards
- ✅ Game playable end-to-end

**Nice to Have (if time permits):**
- Gallery management fully optimized
- All UI polish complete
- Comprehensive error handling
- Performance optimizations

---

## Communication Protocol

**Status Updates:** Every 15 minutes
**Blocker Escalation:** Immediate
**Handoff Points:** Coordinated via Gemini

**Slack/Discord Channel:** TBD
**GitHub Project Board:** TBD

---

## Emergency Fallbacks

**If Claude falls behind:**
- Copilot takes over backend modules
- Reduce PDF compression complexity

**If Copilot falls behind:**
- Use minimal UI (functional over pretty)
- Manual Wails integration by Manus

**If integration fails:**
- Deploy modules separately
- Manual integration by Manus

---

## Launch Commands

**Once code is on GitHub, user runs:**

```bash
# Terminal 1: Claude Code
cd holiday-bin_go
claude-code --task-file=".ai-orchestration/claude-tasks.md"

# Terminal 2: GitHub Copilot
gh copilot suggest --file=".ai-orchestration/copilot-tasks.md"

# Terminal 3: Gemini Orchestration
gemini orchestrate --monitor --plan=".ai-orchestration/MASTER-PLAN.md"

# Terminal 4: Jules Testing
jules test --watch --coverage-min=90

# Terminal 5: Monitor Progress
watch -n 30 'git status && go test ./... -cover'
```

---

**STATUS:** ⏳ READY TO LAUNCH
**WAITING FOR:** GitHub PAT to push code
**TIMER:** 90:00 remaining

---

*This file will be updated in real-time as the sprint progresses.*
