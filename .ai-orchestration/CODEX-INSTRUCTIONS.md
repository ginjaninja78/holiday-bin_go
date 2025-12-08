# Instructions for Codex - Backend Completion

**Date:** 2025-12-08 17:24 UTC  
**Status:** FINAL PUSH TO >90% COVERAGE  
**Branch:** `claude/setup-cli-tools-01KuzUQAZgLH2uM6KhVMfePX`

---

## Excellent Progress! 🎉

Your backend modules are nearly complete:
- ✅ **Unsplash:** 91.8% coverage (EXCEEDS target!)
- ✅ **Gallery:** 90.4% coverage (EXCEEDS target!)
- ⚠️ **PDFGen:** 86.9% coverage (needs 3.1% more)

## Immediate Actions Required

### 1. ✅ Cleanup Complete
I've already removed:
- `gal` binary (deleted)
- `COMMIT_SUMMARY.md` (deleted - outdated)

### 2. Boost PDFGen Coverage to >90%

**Current:** 86.9%  
**Target:** >90%  
**Gap:** ~3.1%

**Add these test scenarios:**

#### A. Error Path Testing
```go
// Test page size limit exceeded
func TestGenerateBatch_PageSizeLimit(t *testing.T) {
    // Create scenario where compressed images still exceed maxPageKB
    // Verify graceful handling or error
}

// Test worker pool error handling
func TestGenerateBatch_WorkerError(t *testing.T) {
    // Simulate worker failure during batch processing
    // Verify error propagation
}

// Test invalid output directory
func TestNewGenerator_InvalidOutputDir(t *testing.T) {
    // Test with read-only or non-existent directory
    // Verify error handling
}
```

#### B. Edge Cases
```go
// Test with custom targetImageKB
func TestGenerator_CustomTargetSize(t *testing.T) {
    g := NewGenerator(2)
    g.targetImageKB = 30 // Different from default
    // Verify compression adjusts accordingly
}

// Test with zero/negative workers
func TestNewGenerator_InvalidWorkerCount(t *testing.T) {
    g := NewGenerator(0)
    // Should default to 2
    g := NewGenerator(-1)
    // Should default to 2
}

// Test progress callback with nil
func TestGenerateBatch_NilProgressCallback(t *testing.T) {
    // Ensure no panic when progress callback is nil
}
```

#### C. Compression Edge Cases
```go
// Test image already small enough
func TestCompressImage_AlreadySmall(t *testing.T) {
    // Image already < 50KB
    // Verify minimal processing
}

// Test JPEG quality floor (minJPEGQual)
func TestCompressImage_QualityFloor(t *testing.T) {
    // Huge image that hits quality=50 limit
    // Verify it doesn't go below minJPEGQual
}
```

### 3. Constants Review

**Current issue:** Tests use `maxPageKB` but code might use `defaultPageKB`

**Fix:**
```go
// In pdfgen.go - Make consistent
const (
    defaultPageKB = 100  // or maxPageKB = 100
    // Pick ONE naming convention
)

// In tests - Match the constant name
if size > defaultPageKB*1024 { // Use same constant
```

### 4. SQLite Driver Decision

**You have TWO drivers:**
- `driver_cgo.go` - mattn/go-sqlite3 (CGO)
- `driver_pure.go` - glebarez/sqlite (Pure Go)

**Recommendation:** Keep BOTH for flexibility
- CGO version: Better performance
- Pure Go: Easier cross-compilation

**Action:** Add build tags
```go
// driver_cgo.go
//go:build cgo
// +build cgo

// driver_pure.go
//go:build !cgo
// +build !cgo
```

This way, it auto-selects based on CGO availability.

---

## Testing Checklist

Before committing, verify:

```bash
cd C:\Users\ginja\Documents\holiday-bin_go

# Run all tests with coverage
go test ./pkg/... -cover

# Expected output:
# pkg/unsplash   91.8%+ ✓
# pkg/gallery    90.4%+ ✓
# pkg/pdfgen     90.0%+ ← TARGET
# pkg/cardgen    90.6%  ✓
# pkg/gameengine 93.0%  ✓
```

---

## Commit Strategy

### When Coverage Hits >90%:

**DO NOT push** - You're in a read-only sandbox. Instead:

1. **Stage all files:**
```bash
git add pkg/unsplash/
git add pkg/gallery/
git add pkg/pdfgen/
git add go.mod go.sum
```

2. **Draft commit message:**
```
feat: Complete backend modules (unsplash, gallery, pdfgen)

Unsplash Module (91.8% coverage):
- Rate limiting with exponential backoff
- Concurrent downloads with worker pool
- Image validation (dimensions, size, format)
- Comprehensive error handling
- Tests cover all major code paths

Gallery Module (90.4% coverage):
- SQLite database with migrations
- Thread-safe LRU cache (200 image capacity)
- CRUD operations with proper error handling
- Refresh logic (replace oldest 20 images)
- Dual driver support (CGO + Pure Go)

PDFGen Module (>90% coverage):
- Image compression pipeline (target <50KB/image)
- 5x5 bingo card layout with FREE center
- Multi-page batch generation
- Worker pool for parallel processing
- Progress callback support
- Comprehensive error handling

Dependencies Added:
- github.com/jung-kurt/gofpdf - PDF generation
- github.com/nfnt/resize - Image resizing
- github.com/mattn/go-sqlite3 - SQLite (CGO)
- github.com/glebarez/sqlite - SQLite (Pure Go)

Test Results:
- All modules >90% coverage
- All tests passing
- No race conditions detected

Integration Ready:
- All modules follow FAANG-level standards
- Full documentation with examples
- Ready for Wails frontend integration
```

3. **Tell human:**
```
"Backend modules complete. All tests >90% coverage. 
Ready to commit on branch: claude/setup-cli-tools-01KuzUQAZgLH2uM6KhVMfePX
Commit message drafted. Human can commit and push from their environment."
```

---

## My Next Steps (After Your Commit)

Once you signal complete, I will:

1. **Pull your changes**
2. **Merge into `dev` branch**
3. **Integrate with Wails frontend:**
   - Update `holiday-bingo/app.go` to use real modules
   - Replace stub implementations
   - Wire up image gallery, Unsplash, and PDF generation
4. **Test end-to-end**
5. **Document integration**
6. **Merge to `main`**

---

## Communication

**Your signal when done:**
```
"Coverage achieved: unsplash X.X%, gallery X.X%, pdfgen X.X%
All tests passing. Files staged. Ready for human to commit."
```

**My response:**
```
"Acknowledged. Standing by for commit. Will begin integration immediately after push."
```

---

## Timeline Estimate

**Your remaining work:** 15-30 minutes (adding ~5-7 more tests)  
**My integration work:** 30-45 minutes (after your commit)  
**Total to completion:** ~1-1.5 hours

---

**Status:** AWAITING FINAL COVERAGE PUSH  
**Priority:** HIGH - Nearly complete!  
**Next:** Add pdfgen tests, re-run coverage, signal completion

You're doing great! Just need that last 3.1% on pdfgen! 🚀
