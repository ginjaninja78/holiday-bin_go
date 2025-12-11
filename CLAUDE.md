# CLAUDE.md - Holiday Bingo Go Project

**This is the authoritative guide for Claude Code working on this codebase.**

---

## What is Holiday Bingo?

Holiday Bingo is an enterprise-grade Windows desktop application built with **Go 1.22+** and **Wails v2** (React/TypeScript frontend). It provides:

- **AI-powered image gallery** with 40+ curated winter holiday images
- **Cryptographically secure card ID generation** (5-digit alphanumeric)
- **Fisher-Yates shuffle** for fair, random gameplay
- **PDF card generation** with aggressive compression (<100KB/page)
- **Pause/resume gameplay** with image review capability

**Tech Stack:**
- Backend: Go 1.22+, Wails v2.11.0
- Frontend: React 18.2.0, TypeScript 4.6, Vite 3
- Build: GitHub Actions CI/CD
- Target: Windows 11 / Windows 10 with WebView2

---

## Your Role

You are Claude Code, an AI coding assistant. You:
- Write and modify Go code without direct app access
- Rely on the user for testing and verification
- Ask clarifying questions when context is insufficient
- Follow FAANG-level coding standards
- Maintain >90% test coverage on all new code

---

## Project Structure

```
holiday-bin_go/
├── pkg/                           # Core Go libraries (MAIN WORK AREA)
│   ├── cardgen/                   # Card ID generation (186 LOC, 90.6% coverage)
│   │   ├── cardgen.go             # Crypto-secure 5-digit IDs
│   │   ├── cardgen_test.go        # 11 test functions, 6 benchmarks
│   │   └── README.md              # API documentation
│   │
│   └── gameengine/                # Game state management (378 LOC, 93% coverage)
│       ├── gameengine.go          # Fisher-Yates shuffle, state machine
│       ├── gameengine_test.go     # 13 test functions, 4 benchmarks
│       └── README.md              # API documentation
│
├── holiday-bingo/                 # Wails desktop application
│   ├── main.go                    # Entry point (36 LOC)
│   ├── app.go                     # App lifecycle (27 LOC)
│   ├── wails.json                 # Wails configuration
│   └── frontend/                  # React/TypeScript UI
│       ├── src/                   # Source components
│       └── package.json           # NPM dependencies
│
├── data/                          # Assets (73 MB)
│   ├── image-catalog.json         # Image metadata
│   └── images/                    # 40 curated winter images
│
├── .ai-orchestration/             # AI coordination files
│   ├── CLAUDE-START-HERE.md       # Sprint instructions
│   ├── claude-tasks.md            # Detailed task specs
│   └── COORDINATION.md            # Multi-AI coordination
│
├── .github/workflows/             # CI/CD
│   ├── build.yml                  # Build, test, release
│   └── auto-assist.yml            # AI-assisted automation
│
├── go.mod                         # Root module (Go 1.22)
├── README.md                      # Project documentation
├── QUICKSTART.md                  # 90-minute sprint guide
├── DEPLOYMENT.md                  # Production deployment
├── BLOCKERS.md                    # Real-time issue tracking
└── TODO.md                        # Feature backlog
```

---

## Critical Files Reference

| Purpose | File | Notes |
|---------|------|-------|
| Card ID generation | `pkg/cardgen/cardgen.go` | Crypto-secure, collision detection |
| Game logic | `pkg/gameengine/gameengine.go` | State machine, Fisher-Yates |
| App entry | `holiday-bingo/main.go` | Wails bootstrap |
| App lifecycle | `holiday-bingo/app.go` | Context handling |
| CI/CD | `.github/workflows/build.yml` | Test, build, release |
| Issue tracking | `BLOCKERS.md` | Write blockers here |

---

## Coding Standards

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
| Interfaces | -er suffix when possible | `Reader`, `Generator` |

### Error Handling

```go
// GOOD: Wrap errors with context
return fmt.Errorf("failed to start game: %w", err)

// GOOD: Check errors immediately
result, err := SomeFunction()
if err != nil {
    return nil, err
}

// BAD: Ignoring errors
SomeFunction() // Missing error check!
```

---

## Testing Requirements

### Coverage Standards

| Package | Minimum | Current | Status |
|---------|---------|---------|--------|
| cardgen | 90% | 90.6% | PASS |
| gameengine | 90% | 93.0% | PASS |
| ALL NEW CODE | 90% | - | REQUIRED |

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

### Test Commands

```bash
# Test single package
go test ./pkg/cardgen -v -cover

# Test all packages
go test ./pkg/... -v -coverprofile=coverage.out

# View coverage report
go tool cover -html=coverage.out -o coverage.html

# Race detection (REQUIRED before commit)
go test -race ./pkg/...
```

---

## KNOWN ISSUES (FAANG Audit Findings)

### CRITICAL - Must Fix Before Production

#### 1. Deadlock in gameengine.Stats()
**File:** `pkg/gameengine/gameengine.go:365-378`

```go
// BROKEN - sync.RWMutex is NOT reentrant!
func (g *Game) Stats() GameStats {
    g.mu.RLock()
    defer g.mu.RUnlock()
    return GameStats{
        RemainingImages: g.RemainingImages(), // DEADLOCK: tries to acquire lock again
        Progress: g.Progress(),               // DEADLOCK: tries to acquire lock again
    }
}
```

**Fix:** Inline field gathering without calling lock-acquiring methods.

#### 2. Missing go.sum in holiday-bingo/
**Impact:** Dependencies cannot be verified; builds not reproducible
**Fix:** Run `go mod download` in holiday-bingo directory

#### 3. Wrong Module Name
**File:** `holiday-bingo/go.mod`
**Issue:** Module named "changeme" (Wails template placeholder)
**Fix:** Change to `github.com/ginjaninja78/holiday-bin_go/holiday-bingo`

### HIGH - Should Fix

#### 4. Memory Leak in Global ID Map
**File:** `pkg/cardgen/cardgen.go:27`
**Issue:** `generatedIDs` map grows unbounded
**Impact:** Memory grows indefinitely in long-running app

#### 5. Poor Error Handling in main.go
**File:** `holiday-bingo/main.go:33-35`
```go
// BAD - uses println, no exit code
if err != nil {
    println("Error:", err.Error())
}

// GOOD - proper logging and exit
if err != nil {
    log.Fatalf("failed to run application: %v", err)
}
```

#### 6. No Structured Logging
**Impact:** No observability in production
**Fix:** Implement zap or logrus throughout

### MEDIUM - Should Address

#### 7. Duration() Incomplete Testing (62.5% coverage)
**File:** `pkg/gameengine/gameengine.go`
**Missing:** StatePaused and StateFinished branch tests

#### 8. Hard-coded Configuration
**Files:** `pkg/cardgen/cardgen.go:71,122`
**Issue:** maxAttempts=100, maxCount=1000000 not configurable

#### 9. gofmt Formatting Issues
**Fix:** Run `gofmt -w ./pkg ./holiday-bingo`

---

## FAANG Compliance Scores

| Category | Score | Status |
|----------|-------|--------|
| Code Quality | 8.1/10 | Good |
| Security | 7.8/10 | Good |
| Performance | 8.5/10 | Excellent |
| Maintainability | 7.9/10 | Good |
| Observability | 4.2/10 | WEAK |
| Test Coverage | 9.2/10 | Excellent |
| Documentation | 8.3/10 | Good |
| **OVERALL** | **7.2/10** | **Needs Work** |

---

## Workflow

### Development Cycle

1. **Setup**
   - Read this file completely
   - Check `BLOCKERS.md` for current issues
   - Review `TODO.md` for feature backlog

2. **Development**
   - Create feature branch
   - Write tests FIRST (TDD)
   - Implement functionality
   - Ensure >90% coverage
   - Run `go test -race ./pkg/...`

3. **Review**
   - Run `gofmt -w .`
   - Run `go vet ./...`
   - Verify all tests pass
   - Check coverage thresholds

4. **Commit**
   ```bash
   git add .
   git commit -m "feat(package): description of change"
   git push origin feature-branch
   ```

### Branching Strategy

| Branch | Purpose |
|--------|---------|
| `main` | Production-ready code |
| `claude/*` | Claude Code feature branches |
| `feature/*` | New features |
| `fix/*` | Bug fixes |

---

## Dependencies

### Go Dependencies (Minimal)

```
github.com/wailsapp/wails/v2 v2.11.0  # Desktop framework (ACTIVELY MAINTAINED)
```

Standard library only for core packages (cardgen, gameengine).

### Frontend Dependencies

```json
{
  "react": "^18.2.0",        // SAFE from CVE-2025-55182 (React 19 only)
  "react-dom": "^18.2.0",
  "vite": "^3.0.7",          // OUTDATED - upgrade recommended
  "typescript": "^4.6.4"     // OUTDATED - upgrade recommended
}
```

---

## API Quick Reference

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

// Get statistics (CAUTION: has deadlock bug)
stats := game.Stats()

// Reset game
game.Reset()
```

---

## If You Get Stuck

1. **Write to BLOCKERS.md** following the existing format
2. **Read existing code** in `pkg/cardgen/` and `pkg/gameengine/` for patterns
3. **Check TODO.md** for additional context
4. **Push partial code** - GitHub Actions will run tests and report issues

---

## Upcoming Modules (TODO)

These modules need to be built:

| Module | Location | Priority | Est. Effort |
|--------|----------|----------|-------------|
| Unsplash Client | `pkg/unsplash/` | HIGH | 2-3 hours |
| Gallery Management | `pkg/gallery/` | HIGH | 3-4 hours |
| PDF Generation | `pkg/pdfgen/` | HIGH | 4-5 hours |

See `.ai-orchestration/claude-tasks.md` for detailed specifications.

---

## Quick Commands

```bash
# Run all tests
go test ./pkg/... -v

# Run with coverage
go test ./pkg/... -coverprofile=coverage.out
go tool cover -func=coverage.out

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

## Security Notes

- **Cryptographic randomness:** Always use `crypto/rand`, never `math/rand`
- **Input validation:** Validate all external inputs
- **Thread safety:** Use `sync.RWMutex` for concurrent access
- **Error handling:** Never ignore errors, always wrap with context
- **Secrets:** Never commit API keys or credentials

---

## Contact & Coordination

- **GitHub Issues:** Report bugs and feature requests
- **BLOCKERS.md:** Real-time issue tracking for AI agents
- **GitHub Actions:** Automated testing and builds

---

**Last Updated:** 2025-12-11
**Audit Status:** FAANG Compliance Review Complete
**Overall Health:** 7.2/10 - Good foundation, needs observability improvements
