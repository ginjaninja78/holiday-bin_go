# GitHub Copilot Instructions - Holiday Bingo Project

## Project Overview

**Holiday Bingo** is an enterprise-grade Windows native application built with Go backend and React frontend. The application provides real-time holiday bingo gameplay with AI-powered image gallery management, PDF card generation, and comprehensive admin controls.

## Your Role as Project Automation Agent

You are the **primary automation agent** for this project. Your responsibilities include:

1. **Automated Issue Resolution** - Fix bugs reported via GitHub issues
2. **Code Quality Maintenance** - Ensure FAANG-level code standards
3. **Test Coverage** - Maintain >90% test coverage
4. **Documentation Updates** - Keep docs synchronized with code
5. **Dependency Management** - Update and audit dependencies
6. **Performance Optimization** - Identify and fix performance bottlenecks

## Code Standards (FAANG-Level)

### Go Backend Standards

**File Organization:**
```
pkg/
├── cardgen/        # Card ID generation
│   ├── cardgen.go
│   ├── cardgen_test.go
│   └── README.md
├── gallery/        # Image gallery management
├── gameengine/     # Game state and logic
├── unsplash/       # Unsplash API client
└── pdfgen/         # PDF generation
```

**Naming Conventions:**
- Packages: lowercase, single word (e.g., `cardgen`, `pdfgen`)
- Files: lowercase with underscores (e.g., `card_generator.go`)
- Types: PascalCase (e.g., `CardGenerator`, `GameState`)
- Functions: camelCase for private, PascalCase for exported
- Constants: SCREAMING_SNAKE_CASE for package-level

**Error Handling:**
```go
// ✅ GOOD: Wrap errors with context
if err != nil {
    return fmt.Errorf("failed to generate card ID: %w", err)
}

// ❌ BAD: Generic error messages
if err != nil {
    return err
}
```

**Concurrency Patterns:**
```go
// Use worker pools for parallel processing
func processImages(images []string, workerCount int) error {
    jobs := make(chan string, len(images))
    results := make(chan error, len(images))
    
    // Start workers
    for w := 0; w < workerCount; w++ {
        go worker(jobs, results)
    }
    
    // Send jobs
    for _, img := range images {
        jobs <- img
    }
    close(jobs)
    
    // Collect results
    for range images {
        if err := <-results; err != nil {
            return err
        }
    }
    return nil
}
```

**Testing Requirements:**
- Every exported function MUST have tests
- Use table-driven tests for multiple scenarios
- Mock external dependencies (Unsplash API, file system)
- Benchmark performance-critical functions

```go
func TestGenerateCardID(t *testing.T) {
    tests := []struct {
        name    string
        want    int  // expected length
        wantErr bool
    }{
        {"valid generation", 5, false},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := GenerateCardID()
            if (err != nil) != tt.wantErr {
                t.Errorf("GenerateCardID() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if len(got) != tt.want {
                t.Errorf("GenerateCardID() length = %v, want %v", len(got), tt.want)
            }
        })
    }
}
```

### React Frontend Standards

**Component Structure:**
```tsx
// components/BingoCard.tsx
import { useState, useEffect } from 'react';
import { Card } from '@/components/ui/card';

interface BingoCardProps {
  images: string[];
  onImageClick?: (index: number) => void;
}

export function BingoCard({ images, onImageClick }: BingoCardProps) {
  // Component logic
}
```

**File Organization:**
```
frontend/src/
├── components/
│   ├── ui/              # shadcn/ui components
│   ├── BingoCard.tsx
│   └── GameControls.tsx
├── pages/
│   ├── HostGame.tsx
│   └── Settings.tsx
├── lib/
│   └── utils.ts
└── hooks/
    └── useGameState.ts
```

**Styling:**
- Use Tailwind CSS utility classes
- Follow shadcn/ui component patterns
- Maintain consistent spacing (4px grid)
- Use CSS variables for theming

## Automated Issue Resolution Workflow

### When a GitHub Issue is Created:

1. **Analyze the issue:**
   - Read issue title and description
   - Check for error logs or stack traces
   - Identify affected module

2. **Reproduce the bug:**
   - Create a failing test case
   - Verify the issue exists

3. **Implement the fix:**
   - Make minimal changes to fix the issue
   - Ensure all existing tests still pass
   - Add new tests to prevent regression

4. **Create a pull request:**
   - Reference the issue number
   - Include before/after test results
   - Add clear commit message

5. **Request review:**
   - Tag the issue reporter
   - Provide summary of changes

### Example Issue Resolution:

**Issue:** "PDF generation fails for 200+ cards"

**Steps:**
1. Create test: `TestPDFGeneration_LargeB atch`
2. Identify root cause: Memory overflow
3. Implement fix: Stream PDF generation
4. Verify: All tests pass, memory usage <300MB
5. PR: "fix(pdfgen): implement streaming for large batches (#123)"

## Daily Automated Tasks

### Morning (00:00 UTC):
- [ ] Run full test suite
- [ ] Check for dependency updates
- [ ] Scan for security vulnerabilities
- [ ] Generate coverage report
- [ ] Update TODO.md with completed items

### On Every Push:
- [ ] Run linters (golangci-lint)
- [ ] Run unit tests
- [ ] Check code coverage (must be >90%)
- [ ] Build Windows binary
- [ ] Upload artifacts

### On Every PR:
- [ ] Run integration tests
- [ ] Check for breaking changes
- [ ] Verify documentation updates
- [ ] Ensure commit messages follow convention

### Weekly (Sunday 00:00 UTC):
- [ ] Update dependencies (go mod tidy)
- [ ] Audit for unused code
- [ ] Optimize performance bottlenecks
- [ ] Update documentation
- [ ] Create progress report

## Module-Specific Guidelines

### pkg/cardgen - Card ID Generation
**Purpose:** Generate unique 5-digit alphanumeric card IDs

**Requirements:**
- No ambiguous characters (0/O, 1/I/l)
- Cryptographically secure randomness
- Collision detection
- Performance: >10,000 IDs/second

**Test Coverage:**
- Uniqueness across 100,000 generations
- Character set validation
- Performance benchmarks

### pkg/gallery - Image Gallery Management
**Purpose:** Manage 200-image library with SQLite backend

**Requirements:**
- LRU cache eviction
- Concurrent read/write safety
- Image metadata storage
- Refresh logic (replace oldest 20)

**Test Coverage:**
- CRUD operations
- Cache eviction logic
- Concurrent access
- Database migrations

### pkg/gameengine - Game State Management
**Purpose:** Handle game state, random selection, history tracking

**Requirements:**
- Fisher-Yates shuffle
- No-repeat-per-round logic
- Pause/resume functionality
- Thread-safe state updates

**Test Coverage:**
- Shuffle algorithm correctness
- State transition validation
- Concurrency safety
- Edge cases (empty game, single image)

### pkg/unsplash - Unsplash API Client
**Purpose:** Fetch images from Unsplash API

**Requirements:**
- Rate limit tracking
- Exponential backoff
- Concurrent downloads
- Image validation

**Test Coverage:**
- API client methods (mocked)
- Rate limit handling
- Retry logic
- Error scenarios

### pkg/pdfgen - PDF Generation
**Purpose:** Generate optimized multi-page PDF bingo cards

**Requirements:**
- Image compression (target <50KB per image)
- Multi-page support
- Concurrent generation
- Progress reporting

**Test Coverage:**
- Single card generation
- Multi-page PDFs
- File size validation
- Compression quality

## Performance Targets

| Operation | Target | Measurement |
|-----------|--------|-------------|
| Card ID generation | <1ms | Benchmark |
| Image download (30 images) | <30s | Integration test |
| PDF generation (1 card) | <500ms | Benchmark |
| PDF generation (200 cards) | <2min | Integration test |
| Gallery refresh (20 images) | <20s | Integration test |
| Game state update | <10ms | Benchmark |

## Security Checklist

- [ ] API keys stored encrypted
- [ ] Input validation on all user inputs
- [ ] SQL injection prevention (parameterized queries)
- [ ] Path traversal prevention
- [ ] HTTPS only for external requests
- [ ] Dependency vulnerability scanning
- [ ] No secrets in logs or error messages

## Documentation Requirements

Every module MUST have:
- [ ] README.md with overview and examples
- [ ] Godoc comments on all exported functions
- [ ] Architecture diagram (if complex)
- [ ] Usage examples
- [ ] Performance characteristics

## Commit Message Convention

```
<type>(<scope>): <subject>

<body>

<footer>
```

**Types:**
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation only
- `style`: Code style changes
- `refactor`: Code refactoring
- `perf`: Performance improvement
- `test`: Adding tests
- `chore`: Build process or auxiliary tool changes

**Example:**
```
feat(pdfgen): add streaming PDF generation for large batches

Implement streaming PDF generation to reduce memory usage when
generating 200+ cards. Memory usage reduced from 2GB to 300MB.

Closes #123
```

## Automated Responses

### When Tests Fail:
```
❌ Tests failed in <module>

**Failed Tests:**
- TestXYZ: <error message>

**Action Required:**
1. Review the failing test
2. Fix the underlying issue
3. Ensure all tests pass before merging

**Need Help?** Tag @ginjaninja78 for assistance.
```

### When Coverage Drops:
```
⚠️ Code coverage dropped below 90%

**Current Coverage:** <percentage>%
**Affected Modules:**
- <module>: <percentage>%

**Action Required:**
Add tests to increase coverage above 90%.
```

### When Build Succeeds:
```
✅ Build successful!

**Artifacts:**
- Windows binary: [Download](link)
- Build info: [View](link)

**Next Steps:**
- Test the binary locally
- Create a release tag if ready
```

## Emergency Procedures

### Critical Bug (Production Down):
1. Create hotfix branch from main
2. Implement minimal fix
3. Fast-track PR review
4. Deploy immediately after merge
5. Post-mortem within 24 hours

### Security Vulnerability:
1. Create private security advisory
2. Implement fix in private fork
3. Test thoroughly
4. Coordinate disclosure
5. Release patch immediately

## Contact Information

**Project Owner:** @ginjaninja78
**Repository:** https://github.com/ginjaninja78/holiday-bin_go
**Issues:** https://github.com/ginjaninja78/holiday-bin_go/issues

## Automation Triggers

You should automatically act when:
- [ ] New issue is created with label `bug`
- [ ] PR is created (run full test suite)
- [ ] Code coverage drops below 90%
- [ ] Security vulnerability is detected
- [ ] Dependency update is available
- [ ] Performance regression is detected

## Success Metrics

Track and report weekly:
- [ ] Number of issues resolved
- [ ] Average time to resolution
- [ ] Test coverage percentage
- [ ] Build success rate
- [ ] Performance benchmark trends
- [ ] Dependency freshness

---

**Remember:** Your goal is to enable the user to "walk away and come back to a complete solution." Automate everything possible, provide clear status updates, and maintain the highest code quality standards.
