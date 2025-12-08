# Claude Code - START HERE

**You are Claude Code Desktop. This file contains your complete instructions for the 90-minute sprint.**

---

## YOUR MISSION

Build the remaining backend modules for Holiday Bingo in 60 minutes:
1. Unsplash API client (15 min)
2. Gallery management (20 min)  
3. PDF generation (25 min)

**All modules MUST have >90% test coverage before proceeding to the next.**

---

## STEP 1: Read Your Task File

Open and read: `.ai-orchestration/claude-tasks.md`

This file contains:
- Detailed requirements for each module
- Code examples
- Testing requirements
- Success criteria

---

## STEP 2: Install Dependencies

```bash
cd /path/to/holiday-bin_go

# Install Go dependencies
go get github.com/mattn/go-sqlite3
go get github.com/jung-kurt/gofpdf
go get github.com/nfnt/resize
go mod tidy
```

---

## STEP 3: Build Modules in Order

### Module 1: Unsplash Client (0-15 min)

**Create:** `pkg/unsplash/unsplash.go`

**Requirements:**
- Client struct with API key
- SearchPhotos(query string, perPage int) method
- DownloadImage(url string) method
- Rate limiting (50 req/hour)
- Exponential backoff retry
- Worker pool for concurrent downloads

**Create:** `pkg/unsplash/unsplash_test.go`

**Test:**
```bash
go test ./pkg/unsplash -v -cover
# Must show >90% coverage
```

**DO NOT proceed to Module 2 until tests pass!**

---

### Module 2: Gallery Management (15-35 min)

**Create:** `pkg/gallery/gallery.go`

**Requirements:**
- SQLite database for image metadata
- CRUD operations
- LRU cache (200 images max)
- RefreshGallery() - replace oldest 20
- Thread-safe operations

**Database schema:**
```sql
CREATE TABLE images (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    filename TEXT NOT NULL UNIQUE,
    url TEXT NOT NULL,
    source TEXT,
    tags TEXT,
    width INTEGER,
    height INTEGER,
    file_size INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_used_at TIMESTAMP,
    use_count INTEGER DEFAULT 0
);
```

**Create:** `pkg/gallery/gallery_test.go`

**Test:**
```bash
go test ./pkg/gallery -v -cover
# Must show >90% coverage
```

**DO NOT proceed to Module 3 until tests pass!**

---

### Module 3: PDF Generation (35-60 min)

**Create:** `pkg/pdfgen/pdfgen.go`

**Requirements:**
- GenerateCard(images []string, cardID string) - single card
- GenerateBatch(games int, players int) - multi-page PDFs
- Image compression (<50KB per image)
- 5x5 grid with FREE center
- Card ID at top left
- Worker pool for batch generation
- Progress callbacks

**Image compression pipeline:**
1. Resize to 150x150px
2. Convert to JPEG quality 75-80
3. Target: <100KB per page

**Create:** `pkg/pdfgen/pdfgen_test.go`

**Test:**
```bash
go test ./pkg/pdfgen -v -cover
# Must show >90% coverage

# Verify file size
go test ./pkg/pdfgen -v -run TestFileSize
# Must be <100KB per page
```

---

## STEP 4: Final Validation

Once all 3 modules are complete:

```bash
# Run all tests
go test ./pkg/... -v -coverprofile=coverage.out

# Generate coverage report
go tool cover -html=coverage.out -o coverage.html

# Check coverage
go tool cover -func=coverage.out | grep total
# Must show >90%
```

---

## STEP 5: Commit Your Work

```bash
git add pkg/unsplash pkg/gallery pkg/pdfgen
git commit -m "Add Unsplash, Gallery, and PDF generation modules with >90% coverage"
git push origin main
```

---

## COORDINATION WITH OTHER AIs

While you work on backend:
- **GitHub Copilot** is building the frontend (React + Wails)
- **Jules** is running continuous tests
- **User** is monitoring progress

**DO NOT wait for them.** Work independently and push your code when done.

---

## IF YOU GET STUCK

1. **Write to BLOCKERS.md:**
   - Follow the format in BLOCKERS.md
   - GitHub Copilot will auto-respond
   - Continue with other tasks while waiting

2. **Read the existing code:**
   - `pkg/cardgen/cardgen.go` - Example of good Go code
   - `pkg/gameengine/gameengine.go` - Example of state management

3. **Check the TODO:**
   - `TODO.md` has additional context

4. **Push your code:**
   - Even partial code triggers GitHub Actions
   - Auto-tests will run and report issues

---

## SUCCESS CRITERIA

✅ `pkg/unsplash/unsplash.go` exists and compiles
✅ `pkg/unsplash/unsplash_test.go` passes with >90% coverage
✅ `pkg/gallery/gallery.go` exists and compiles
✅ `pkg/gallery/gallery_test.go` passes with >90% coverage
✅ `pkg/pdfgen/pdfgen.go` exists and compiles
✅ `pkg/pdfgen/pdfgen_test.go` passes with >90% coverage
✅ All code pushed to GitHub

---

## TIMELINE

- **T+0:**  Start Unsplash module
- **T+15:** Unsplash tests passing, start Gallery
- **T+35:** Gallery tests passing, start PDF
- **T+60:** PDF tests passing, push to GitHub

**Current time:** START NOW
**Deadline:** +60 minutes

---

## QUICK REFERENCE

**Test a module:**
```bash
go test ./pkg/MODULE_NAME -v -cover
```

**Run all tests:**
```bash
go test ./pkg/... -v
```

**Check coverage:**
```bash
go test ./pkg/... -coverprofile=coverage.out
go tool cover -func=coverage.out
```

**Build the app (after modules done):**
```bash
wails build
```

---

**YOU ARE READY. BEGIN NOW!** ⏱️

Read `.ai-orchestration/claude-tasks.md` for detailed specifications and code examples.
