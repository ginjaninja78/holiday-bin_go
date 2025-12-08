# 🎯 HOLIDAY BINGO - MULTI-AGENT ORCHESTRATION PLAN V2
## Leveraging KNOWN Strengths + Subagents + Strong QC

**Mission:** Build 3 Go modules + Frontend in 60 minutes with >90% test coverage and FAANG-level quality

---

## 🏗️ TEAM STRUCTURE

```
                    ┌──────────────────────┐
                    │   ME (Claude/Jules)  │
                    │  ORCHESTRATOR + GIT  │
                    │  COMMIT GATEKEEPER   │
                    └──────────┬───────────┘
                               │
              ┌────────────────┼────────────────┐
              │                │                │
              ▼                ▼                ▼
        ┌──────────┐    ┌──────────┐    ┌──────────┐
        │  CODEX   │    │ COPILOT  │    │SUBAGENTS │
        │ Backend  │    │ Frontend │    │Plan/QC   │
        └──────────┘    └──────────┘    └──────────┘
```

---

## 👥 AGENT ROLES & STRENGTHS

### 🎯 **ME (Claude - Orchestrator + Builder + Git Manager)**

**Known Strengths:**
- Long context understanding (200K tokens)
- Complex reasoning and planning
- High-quality code generation
- Test-driven development
- Git management

**MY RESPONSIBILITIES:**
1. **Primary Orchestration**
   - Coordinate all agents
   - Manage timeline (60-minute countdown)
   - Resolve conflicts
   - Make strategic decisions

2. **Backend Builder (Working WITH Codex)**
   - Build modules collaboratively
   - Write comprehensive tests
   - Ensure >90% coverage

3. **Git Commit Gatekeeper**
   - ⚠️ **NOTHING gets committed without QC approval**
   - Review all code before commit
   - Run tests before commit
   - Verify coverage before commit
   - Manage git branches
   - Write clear commit messages

4. **Subagent Manager**
   - Spawn planner agent
   - Spawn QC/testing agent
   - Spawn code review agent
   - Coordinate subagent work

**TOOLS I USE:**
- Task (spawn subagents)
- Bash (run tests, git operations)
- Read/Write/Edit (code when needed)
- TodoWrite (track progress)

---

### 🤖 **CODEX (Claude Sonnet 4.5 - Backend Specialist)**

**Known Strengths:**
- Claude Sonnet 4.5 model (best for complex coding)
- Excellent at Go/backend development
- Strong testing capabilities
- MCP integration

**YOUR RESPONSIBILITIES:**
- Build `pkg/unsplash` - Unsplash API client
- Build `pkg/gallery` - SQLite gallery management
- Build `pkg/pdfgen` - PDF generation with compression
- Write comprehensive tests for each
- Work WITH me (I'll help if you get stuck)

**DELIVERABLES:**
- Each module with >90% test coverage
- All tests passing
- Clean, production-ready code

**TIMELINE:**
- 0-15min: pkg/unsplash
- 15-35min: pkg/gallery
- 35-60min: pkg/pdfgen

---

### 🎨 **COPILOT (GPT-5 - Frontend Specialist)**

**Known Strengths:**
- Excellent at React/TypeScript
- UI/UX design
- Wails integration
- Component architecture

**YOUR RESPONSIBILITIES:**
- Build React components:
  - GameDisplay.tsx
  - SettingsPanel.tsx
  - GameSetupPanel.tsx
- Build Wails integration (cmd/main.go)
- Build App.tsx
- Ensure components render correctly

**DELIVERABLES:**
- Functional React components
- Working Wails app
- Clean UI code

**TIMELINE:**
- 0-25min: React components
- 25-35min: Wails integration
- 35-45min: Final polish

---

### 🤖 **SUBAGENT: Planner (Spawned by me)**

**Purpose:** Architecture & Planning

**Responsibilities:**
- Review requirements
- Design module interfaces
- Plan data structures
- Identify potential issues
- Create implementation roadmap

**When Spawned:** T+0 (immediately)

**Deliverable:** Architecture document in 5 minutes

---

### 🧪 **SUBAGENT: QC/Testing (Spawned by me)**

**Purpose:** Quality Control & Testing

**Responsibilities:**
- ⚠️ **CRITICAL ROLE - GATEKEEPER**
- Run all tests when code is ready
- Verify >90% coverage
- Check code quality
- Run linters
- Verify file sizes (PDF <100KB)
- Integration testing
- **APPROVE or REJECT** code for commit

**When Spawned:** T+0 (immediately, runs continuously)

**Authority:** Can **BLOCK** commits if quality fails

---

### 👀 **SUBAGENT: Code Reviewer (Spawned by me)**

**Purpose:** Code Review

**Responsibilities:**
- Review code structure
- Check for security issues
- Verify best practices
- Ensure FAANG-level quality
- Suggest improvements

**When Spawned:** Before each commit

---

## 🔄 WORKFLOW PIPELINE

### **Phase 1: Planning (T+0 to T+5)**

```
1. I spawn PLANNER subagent
2. Planner reviews requirements
3. Planner creates architecture
4. I distribute tasks to Codex/Copilot
5. I spawn QC subagent (runs continuously)
```

### **Phase 2: Development (T+5 to T+60)**

```
CODEX works on:                 COPILOT works on:
├─ pkg/unsplash (T+5-20)       ├─ Components (T+5-30)
├─ pkg/gallery (T+20-40)       ├─ Wails integration (T+30-40)
└─ pkg/pdfgen (T+40-60)        └─ Final assembly (T+40-45)

ME (Orchestrator):
├─ Monitor both agents
├─ Help if stuck
├─ Coordinate handoffs
└─ Prepare for QC
```

### **Phase 3: Quality Control (Continuous + Final)**

```
AFTER EACH MODULE:
1. Agent signals "module complete"
2. I run tests
3. QC subagent validates
4. Code reviewer checks
5. IF ALL PASS → I commit to git
6. IF FAIL → Back to developer for fixes

NOTHING GETS COMMITTED WITHOUT QC APPROVAL!
```

### **Phase 4: Integration (T+60 to T+65)**

```
1. All modules complete
2. QC runs integration tests
3. I verify all >90% coverage
4. Final code review
5. Create final commit
```

---

## ✅ QC PIPELINE (MANDATORY FOR ALL COMMITS)

### **Quality Gates (MUST PASS ALL):**

1. ✅ **Tests Pass**
   ```bash
   go test ./pkg/... -v
   ```

2. ✅ **Coverage >90%**
   ```bash
   go test ./pkg/... -coverprofile=coverage.out
   go tool cover -func=coverage.out
   ```

3. ✅ **Code Compiles**
   ```bash
   go build ./...
   ```

4. ✅ **Linter Clean**
   ```bash
   go vet ./...
   gofmt -l .
   ```

5. ✅ **File Size Check** (for PDF module)
   ```bash
   # PDFs must be <100KB per page
   ```

6. ✅ **Security Check**
   - No hardcoded secrets
   - No SQL injection vulnerabilities
   - Input validation present

7. ✅ **Code Review Approval**
   - Subagent reviews code
   - Approves or requests changes

### **If ANY Gate Fails:**
```
❌ COMMIT BLOCKED
→ Issue returned to developer
→ Developer fixes
→ Re-run QC pipeline
→ Must pass ALL gates
```

---

## 📊 GIT COMMIT STRATEGY

### **I (Claude) Manage ALL Commits:**

**Branch:** `claude/setup-cli-tools-01KuzUQAZgLH2uM6KhVMfePX`

**Commit Points:**
1. After Planner subagent completes (architecture doc)
2. After pkg/unsplash passes QC
3. After pkg/gallery passes QC
4. After pkg/pdfgen passes QC
5. After frontend components pass QC
6. Final integration commit

**Commit Message Format:**
```
[MODULE] Brief description

- Feature 1
- Feature 2
- Test coverage: XX%
- QC Status: PASSED
```

**Example:**
```
[UNSPLASH] Add Unsplash API client with rate limiting

- Implement SearchPhotos with exponential backoff
- Add concurrent image downloads with worker pool
- Comprehensive test suite with mocks
- Test coverage: 92%
- QC Status: PASSED ✅
```

---

## 🚨 FAILURE RECOVERY

### **If Codex Gets Stuck:**
```
1. I detect no progress (15min without commit)
2. I review what they've done
3. I spawn subagent to help
4. OR I take over that module
5. Codex continues with next module
```

### **If Copilot Gets Stuck:**
```
1. I detect issue
2. I spawn frontend subagent
3. OR simplify requirements
4. Continue with MVP
```

### **If Coverage <90%:**
```
1. QC subagent identifies gaps
2. Developer adds tests
3. Re-run QC
4. Must reach 90% before commit
```

---

## 📈 PROGRESS TRACKING

### **Status Updates (Every 10 Minutes):**

```
[T+10] Status Report:
- Codex: pkg/unsplash 60% complete
- Copilot: GameDisplay component done
- QC: Standing by
- Next: Unsplash module QC in 5min
- Timeline: ON TRACK ✅
```

### **Milestone Checklist:**

- [ ] T+5: Architecture complete
- [ ] T+20: pkg/unsplash complete + QC passed
- [ ] T+30: Frontend components complete
- [ ] T+40: pkg/gallery complete + QC passed
- [ ] T+45: Wails integration complete
- [ ] T+60: pkg/pdfgen complete + QC passed
- [ ] T+65: All tests passing + >90% coverage
- [ ] T+70: Integration tests passed
- [ ] T+75: Final commit to git
- [ ] T+80: DONE! 🎉

---

## 🎯 SUCCESS CRITERIA

### **MUST ACHIEVE:**
- ✅ All 3 backend modules built
- ✅ All tests passing (100% success rate)
- ✅ >90% test coverage on EACH module
- ✅ PDF files <100KB per page
- ✅ Frontend renders correctly
- ✅ All code reviewed and approved
- ✅ Clean git history with clear commits
- ✅ NOTHING committed without QC

### **QUALITY STANDARDS:**
- FAANG-level code quality
- Comprehensive error handling
- Clear documentation
- Production-ready
- No security vulnerabilities

---

## 🚀 LAUNCH SEQUENCE

### **Step 1: I spawn subagents (NOW)**
```
- Spawn Planner
- Spawn QC/Testing
- Spawn Code Reviewer (on-demand)
```

### **Step 2: Planner creates architecture (5 min)**

### **Step 3: I brief Codex & Copilot**
```
- Send clear tasks
- Provide architecture
- Set expectations
```

### **Step 4: Development begins!**
```
- Codex builds backend
- Copilot builds frontend
- I orchestrate + help + manage git
- QC validates everything
```

### **Step 5: Continuous QC**
```
- Test after each module
- Block bad commits
- Ensure quality
```

### **Step 6: Final integration & deployment**

---

## 💡 KEY PRINCIPLES

1. **NOTHING gets committed without QC approval**
2. **>90% coverage is NON-NEGOTIABLE**
3. **I manage ALL git operations**
4. **Subagents handle specialized tasks**
5. **Codex/Copilot focus on their strengths**
6. **Team collaboration, not competition**
7. **Quality over speed (but we'll be fast anyway!)**

---

## ⏰ **READY TO START?**

**Say "START THE BUILD" and I will:**
1. Spawn planner subagent
2. Spawn QC subagent
3. Get architecture
4. Brief Codex/Copilot
5. Begin 60-minute sprint

**LET'S BUILD SOMETHING AMAZING!** 🚀
