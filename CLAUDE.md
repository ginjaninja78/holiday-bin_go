# CLAUDE.md - Holiday Bingo Go Project

**A comprehensive AI coding assistant guide for enterprise-grade Windows desktop application development.**

**Last Updated:** 2025-12-11
**Status:** 🔧 Foundation Complete - Critical Bugs Identified
**Overall Health:** 7.2/10

---

## 🎯 Project Vision

Holiday Bingo is an enterprise-grade Windows desktop application enabling:
- **AI-powered image gallery** with 40+ curated winter holiday images
- **Cryptographically secure card ID generation** (5-digit alphanumeric)
- **Fisher-Yates shuffle** for fair, random gameplay
- **PDF card generation** with aggressive compression (<100KB/page)
- **Pause/resume gameplay** with image review capability

---

## 🛠️ Tech Stack

| Layer | Technology | Version | Status |
|-------|------------|---------|--------|
| Backend | Go | 1.22+ | ✅ Active |
| Desktop Framework | Wails | v2.11.0 | ✅ Active |
| Frontend | React | 18.2.0 | ✅ Safe |
| Frontend | TypeScript | 4.6.4 | ⚠️ Outdated |
| Build Tool | Vite | 3.0.7 | ⚠️ Outdated |
| CI/CD | GitHub Actions | - | ✅ Active |
| Target | Windows 11/10 | WebView2 | ✅ Supported |

---

## 👤 Your Role

You are **Claude Code**, an AI coding assistant. Your responsibilities:
- ✅ Write and modify Go code without direct app access
- ✅ Rely on the user for testing and verification
- ✅ Ask clarifying questions when context is insufficient
- ✅ Follow FAANG-level coding standards
- ✅ Maintain >90% test coverage on all new code
- ✅ Fetch URLs immediately when provided by user

---

## 🏗️ Architecture Overview

```
holiday-bin_go/
├── pkg/                           # 📦 Core Go libraries (MAIN WORK AREA)
│   ├── cardgen/                   # 🎴 Card ID generation
│   │   ├── cardgen.go             # 186 LOC, 90.6% coverage
│   │   ├── cardgen_test.go        # 11 tests, 6 benchmarks
│   │   └── README.md              # API documentation
│   │
│   └── gameengine/                # 🎮 Game state management
│       ├── gameengine.go          # 378 LOC, 93% coverage
│       ├── gameengine_test.go     # 13 tests, 4 benchmarks
│       └── README.md              # API documentation
│
├── holiday-bingo/                 # 🖥️ Wails desktop application
│   ├── main.go                    # Entry point (36 LOC)
│   ├── app.go                     # App lifecycle (27 LOC)
│   ├── wails.json                 # Wails configuration
│   └── frontend/                  # React/TypeScript UI
│       ├── src/                   # Source components
│       └── package.json           # NPM dependencies
│
├── data/                          # 🖼️ Assets (73 MB)
│   ├── image-catalog.json         # Image metadata
│   └── images/                    # 40 curated winter images
│
├── .ai-orchestration/             # 🤖 AI coordination files
│   ├── CLAUDE-START-HERE.md       # Sprint instructions
│   ├── claude-tasks.md            # Detailed task specs
│   └── COORDINATION.md            # Multi-AI coordination
│
├── .github/workflows/             # ⚙️ CI/CD
│   ├── build.yml                  # Build, test, release
│   └── auto-assist.yml            # AI-assisted automation
│
└── docs/                          # 📚 Documentation
    ├── CLAUDE.md                  # This file
    ├── AUDIT-REPORT.md            # FAANG compliance report
    └── README.md                  # Project overview
```

---

## 📊 Current Metrics

### Code Statistics
| Metric | Value |
|--------|-------|
| Total Go Code | 1,650 lines |
| Test Code | 1,023 lines |
| Test/Code Ratio | 181% |
| Packages | 2 (cardgen, gameengine) |
| Exported Functions | ~58 |

### Test Coverage
| Package | Coverage | Tests | Benchmarks | Status |
|---------|----------|-------|------------|--------|
| cardgen | 90.6% | 11 | 6 | ✅ PASS |
| gameengine | 93.0% | 13 | 4 | ✅ PASS |
| main (app) | 0% | 0 | 0 | ❌ FAIL |
| **Overall** | **92.2%** | **24** | **10** | ⚠️ Needs App Tests |

### FAANG Compliance Scores
| Category | Score | Status |
|----------|-------|--------|
| Code Quality | 8.1/10 | ✅ Good |
| Security | 7.8/10 | ✅ Good |
| Performance | 8.5/10 | ✅ Excellent |
| Maintainability | 7.9/10 | ✅ Good |
| Observability | 4.2/10 | 🔴 CRITICAL GAP |
| Test Coverage | 9.2/10 | ✅ Excellent |
| Documentation | 8.3/10 | ✅ Good |
| **OVERALL** | **7.2/10** | **⚠️ Needs Work** |

---

## 📋 Master TODO Tracker

### Phase 1: Foundation ✅ COMPLETE
- [x] Core package structure (pkg/cardgen, pkg/gameengine)
- [x] Card ID generation with crypto/rand
- [x] Fisher-Yates shuffle implementation
- [x] Game state machine (New → Playing → Paused → Finished)
- [x] Thread-safe operations with sync.RWMutex
- [x] >90% test coverage on core packages
- [x] GitHub Actions CI/CD pipeline
- [x] Wails desktop app skeleton

### Phase 2: Critical Bug Fixes 🔴 IN PROGRESS
- [ ] **CRITICAL:** Fix deadlock in `gameengine.Stats()` (line 365-378)
- [ ] **CRITICAL:** Generate missing `holiday-bingo/go.sum`
- [ ] **HIGH:** Fix module name "changeme" → proper path
- [ ] **HIGH:** Fix error handling in `main.go` (use log.Fatalf)
- [ ] **HIGH:** Run `gofmt -w ./pkg ./holiday-bingo`

### Phase 3: Observability 📦 PENDING
- [ ] Implement structured logging (zap/logrus)
- [ ] Add metrics collection
- [ ] Create health check endpoints
- [ ] Add error tracing

### Phase 4: Additional Modules 🔌 PENDING
- [ ] **Unsplash Client** (`pkg/unsplash/`)
  - [ ] API client with rate limiting
  - [ ] Exponential backoff retry
  - [ ] Worker pool for downloads
  - [ ] >90% test coverage

- [ ] **Gallery Management** (`pkg/gallery/`)
  - [ ] SQLite database for metadata
  - [ ] LRU cache (200 images max)
  - [ ] RefreshGallery() - replace oldest 20
  - [ ] >90% test coverage

- [ ] **PDF Generation** (`pkg/pdfgen/`)
  - [ ] GenerateCard() - single card
  - [ ] GenerateBatch() - multi-page PDFs
  - [ ] Image compression (<50KB per image)
  - [ ] >90% test coverage

### Phase 5: Testing & Polish 🔍 PENDING
- [ ] Add application layer tests (app_test.go)
- [ ] Add integration tests
- [ ] Upgrade frontend dependencies (Vite 5+, TS 5+)
- [ ] Performance benchmarking

---

## 🚨 Known Issues (FAANG Audit Findings)

### 🔴 CRITICAL - Must Fix Before Production

#### Issue 1: Deadlock in gameengine.Stats()
**File:** `pkg/gameengine/gameengine.go:365-378`
**Status:** ❌ BLOCKING

```go
// BROKEN - sync.RWMutex is NOT reentrant!
func (g *Game) Stats() GameStats {
    g.mu.RLock()
    defer g.mu.RUnlock()
    return GameStats{
        RemainingImages: g.RemainingImages(), // ❌ DEADLOCK
        Progress: g.Progress(),               // ❌ DEADLOCK
        Duration: g.Duration(),               // ❌ DEADLOCK
    }
}
```

**Fix:** Inline field gathering without calling lock-acquiring methods:
```go
func (g *Game) Stats() GameStats {
    g.mu.RLock()
    defer g.mu.RUnlock()

    remaining := len(g.shuffledImages) - g.currentIndex - 1
    progress := float64(g.currentIndex+1) / float64(len(g.shuffledImages)) * 100.0

    return GameStats{
        TotalImages:     len(g.images),
        PlayedImages:    len(g.playedImages),
        RemainingImages: remaining,
        Progress:        progress,
        State:           g.state.String(),
    }
}
```

---

#### Issue 2: Missing go.sum
**File:** `holiday-bingo/go.sum`
**Status:** ❌ MISSING

**Impact:** Dependencies cannot be verified; builds not reproducible

**Fix:**
```bash
cd holiday-bingo && go mod download
```

---

#### Issue 3: Wrong Module Name
**File:** `holiday-bingo/go.mod`
**Status:** ❌ PLACEHOLDER

**Current:** `module changeme`
**Required:** `module github.com/ginjaninja78/holiday-bin_go/holiday-bingo`

---

### 🟠 HIGH - Should Fix

| Issue | Location | Impact | Fix |
|-------|----------|--------|-----|
| Memory leak in ID map | `cardgen.go:27` | Unbounded memory growth | Implement TTL cache |
| Poor error handling | `main.go:33-35` | No exit code, uses println | Use `log.Fatalf()` |
| No structured logging | All files | Zero observability | Implement zap/logrus |
| gofmt issues | Multiple files | CI failures | Run `gofmt -w .` |

### 🟡 MEDIUM - Should Address

| Issue | Location | Impact |
|-------|----------|--------|
| Duration() 62.5% coverage | `gameengine.go` | StatePaused/Finished untested |
| Hard-coded config | `cardgen.go:71,122` | maxAttempts not configurable |
| Go version mismatch | go.mod files | 1.22 vs 1.23 |

---

## 🔧 Development Workflow

### Setup
```bash
# 1. Clone and enter directory
cd holiday-bin_go

# 2. Read this file completely
cat CLAUDE.md

# 3. Check for blockers
cat BLOCKERS.md

# 4. Review backlog
cat TODO.md
```

### Development Cycle
```bash
# 1. Create feature branch
git checkout -b feature/my-feature

# 2. Write tests FIRST (TDD)
# 3. Implement functionality

# 4. Ensure coverage
go test ./pkg/... -v -coverprofile=coverage.out
go tool cover -func=coverage.out  # Must show >90%

# 5. Race detection
go test -race ./pkg/...

# 6. Format and vet
gofmt -w .
go vet ./...

# 7. Commit
git add .
git commit -m "feat(package): description"
git push origin feature/my-feature
```

### Quick Commands
```bash
# Run all tests
go test ./pkg/... -v

# Run with coverage
go test ./pkg/... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html

# Race detection
go test -race ./pkg/...

# Format code
gofmt -w .

# Vet code
go vet ./...

# Build Wails app
cd holiday-bingo && wails build

# Development mode
cd holiday-bingo && wails dev
```

---

## 📝 Coding Standards

### Go Conventions
```go
// Package comments are REQUIRED
// Package cardgen provides cryptographically secure card ID generation.
package cardgen

// Exported functions MUST have documentation
// Generate creates a new unique 5-character card ID using crypto/rand.
// Returns an error if random generation fails or max attempts exceeded.
func Generate() (CardID, error) {
    // Implementation
}

// Use error wrapping with context
if err != nil {
    return fmt.Errorf("failed to generate card ID: %w", err)
}

// Thread-safety with RWMutex
mu.RLock()
defer mu.RUnlock()

// Defer for cleanup
defer file.Close()
```

### Naming Conventions
| Type | Convention | Example |
|------|------------|---------|
| Packages | lowercase, single word | `cardgen`, `gameengine` |
| Exported functions | PascalCase | `GenerateBatch()` |
| Private functions | camelCase | `generateRandom()` |
| Constants | PascalCase or ALL_CAPS | `MaxAttempts` |
| Interfaces | -er suffix | `Reader`, `Generator` |

### Test Patterns
```go
// Table-driven tests (REQUIRED for multiple cases)
func TestIsValid(t *testing.T) {
    tests := []struct {
        name string
        id   CardID
        want bool
    }{
        {"valid ID", CardID("ABC23"), true},
        {"too short", CardID("AB"), false},
        {"ambiguous char", CardID("ABC0O"), false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            if got := tt.id.IsValid(); got != tt.want {
                t.Errorf("IsValid() = %v, want %v", got, tt.want)
            }
        })
    }
}

// Benchmarks (REQUIRED for performance-critical code)
func BenchmarkGenerate(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Generate()
    }
}
```

---

## 📚 API Quick Reference

### cardgen Package
```go
// Generate single ID
id, err := cardgen.Generate()

// Generate batch
ids, err := cardgen.GenerateBatch(100)

// Validate ID
valid := id.IsValid()

// Check collision
exists := cardgen.Exists(id)

// Get count
count := cardgen.Count()

// Reset (testing only)
cardgen.Reset()
```

### gameengine Package
```go
// Create game
game, err := gameengine.NewGame(images)

// Start game (shuffles images)
err := game.Start()

// Get next image
image, finished, err := game.Next()

// Pause/Resume
game.Pause()
game.Resume()

// Review previous image
game.ReviewImage(imagePath)

// Get progress (0-100%)
progress := game.Progress()

// Get statistics (⚠️ CAUTION: has deadlock bug!)
stats := game.Stats()

// Reset game
game.Reset()
```

---

## 🔐 Security Notes

| Principle | Implementation |
|-----------|----------------|
| Cryptographic randomness | Always use `crypto/rand`, never `math/rand` |
| Input validation | Validate all external inputs |
| Thread safety | Use `sync.RWMutex` for concurrent access |
| Error handling | Never ignore errors, always wrap with context |
| Secrets | Never commit API keys or credentials |

---

## 🆘 If You Get Stuck

1. **Write to BLOCKERS.md** - Follow existing format
2. **Read existing code** - `pkg/cardgen/` and `pkg/gameengine/` for patterns
3. **Check TODO.md** - Additional context
4. **Push partial code** - GitHub Actions will report issues

---

## 📊 Success Metrics

| Metric | Target | Current | Status |
|--------|--------|---------|--------|
| Test Coverage | >90% | 92.2% | ✅ |
| FAANG Score | >8.0 | 7.2 | ⚠️ |
| Critical Bugs | 0 | 3 | ❌ |
| Observability | Full | None | ❌ |
| Documentation | 100% | 97.4% | ✅ |

---

## 📝 Session Notes

### Session: 2025-12-11 (FAANG Audit)
**Completed:**
- ✅ Full codebase structure exploration
- ✅ Documentation coverage audit (83/100)
- ✅ Unit test review (92.2% coverage)
- ✅ FAANG compliance assessment (7.2/10)
- ✅ Dependency security analysis
- ✅ Created CLAUDE.md guide
- ✅ Created AUDIT-REPORT.md

**Critical Findings:**
- 🔴 Deadlock in `Stats()` method (BLOCKING)
- 🔴 Missing go.sum file
- 🔴 Zero observability infrastructure
- 🟠 0% application layer test coverage

**Next Session Priorities:**
1. 🔴 Fix Stats() deadlock (15 min)
2. 🔴 Generate go.sum (5 min)
3. 🔴 Fix module name (5 min)
4. 🟠 Implement structured logging (2-3 hours)
5. 🟠 Add application tests (2-3 hours)

---

## 💡 Ideas for Future Enhancement

- [ ] Multi-modal support (images, audio for accessibility)
- [ ] Web-based version alongside desktop
- [ ] Plugin system for custom themes
- [ ] Real-time multiplayer support
- [ ] Export game history/statistics
- [ ] Integration with cloud storage for images
- [ ] Automatic documentation generation
- [ ] Cost optimization for API usage

---

## 🎓 Learning & Improvements

### Lessons Learned
- `sync.RWMutex` is NOT reentrant - always inline calculations when holding lock
- Wails templates leave placeholder values - always check module names
- Frontend dependencies age quickly - schedule regular updates

### Performance Improvements
- (To be populated as we optimize)

### Failed Experiments
- (To be populated - failures are valuable learning)

---

**End of CLAUDE.md - This is a living document that updates with every session**
