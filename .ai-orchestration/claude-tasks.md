# Claude Code - Heavy Lifting Tasks

**Priority:** CRITICAL PATH
**Time Allocation:** 60 minutes
**Coverage Requirement:** >90% for all modules

---

## Task 1: Unsplash API Client (15 min)

**Location:** `pkg/unsplash/`

**Requirements:**
1. Create `unsplash.go` with:
   - Client struct with API key configuration
   - SearchPhotos(query string, perPage int) method
   - DownloadImage(url string) method
   - Rate limiting (50 req/hour demo, 5000 req/hour production)
   - Exponential backoff retry logic
   - Concurrent downloads using worker pool pattern
   - Image validation (format, size, dimensions)

2. Create `unsplash_test.go` with:
   - Mock API responses
   - Rate limiting tests
   - Concurrent download tests
   - Error handling tests
   - Coverage >90%

**API Reference:**
- Endpoint: `https://api.unsplash.com/search/photos`
- Headers: `Authorization: Client-ID {API_KEY}`
- Query params: `query`, `per_page`, `page`, `orientation`
- Rate limit headers: `X-Ratelimit-Remaining`, `X-Ratelimit-Limit`

**Example:**
```go
package unsplash

import (
    "context"
    "net/http"
    "time"
)

type Client struct {
    apiKey     string
    httpClient *http.Client
    rateLimit  *RateLimiter
}

func NewClient(apiKey string) *Client {
    return &Client{
        apiKey:     apiKey,
        httpClient: &http.Client{Timeout: 30 * time.Second},
        rateLimit:  NewRateLimiter(50, time.Hour), // Demo limit
    }
}

func (c *Client) SearchPhotos(ctx context.Context, query string, perPage int) ([]Photo, error) {
    // Implement with rate limiting and retry logic
}
```

---

## Task 2: Gallery Management (20 min)

**Location:** `pkg/gallery/`

**Requirements:**
1. Create `gallery.go` with:
   - SQLite database schema for image metadata
   - CRUD operations (Create, Read, Update, Delete)
   - LRU cache implementation (maintain 200 images max)
   - RefreshGallery() - replace oldest 20 images
   - GetRandomImages(count int) for card generation
   - Thread-safe operations

2. Database schema:
```sql
CREATE TABLE images (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    filename TEXT NOT NULL UNIQUE,
    url TEXT NOT NULL,
    source TEXT, -- 'ai_generated' or 'unsplash'
    tags TEXT, -- JSON array
    width INTEGER,
    height INTEGER,
    file_size INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_used_at TIMESTAMP,
    use_count INTEGER DEFAULT 0
);

CREATE INDEX idx_last_used ON images(last_used_at);
CREATE INDEX idx_source ON images(source);
```

3. Create `gallery_test.go` with:
   - Database initialization tests
   - CRUD operation tests
   - LRU eviction tests
   - Refresh logic tests (verify oldest 20 replaced)
   - Concurrent access tests
   - Coverage >90%

**Example:**
```go
package gallery

import (
    "database/sql"
    _ "github.com/mattn/go-sqlite3"
)

type Gallery struct {
    db    *sql.DB
    cache *LRUCache
}

func NewGallery(dbPath string) (*Gallery, error) {
    db, err := sql.Open("sqlite3", dbPath)
    if err != nil {
        return nil, err
    }
    
    g := &Gallery{
        db:    db,
        cache: NewLRUCache(200),
    }
    
    if err := g.initSchema(); err != nil {
        return nil, err
    }
    
    return g, nil
}

func (g *Gallery) RefreshGallery(newImages []Image) error {
    // Get oldest 20 images
    // Delete them
    // Insert new images
    // Update cache
}
```

---

## Task 3: PDF Generation with Compression (25 min)

**Location:** `pkg/pdfgen/`

**Requirements:**
1. Create `pdfgen.go` with:
   - GenerateCard(images []string, cardID string) - single card
   - GenerateBatch(games int, players int) - multi-page PDFs
   - Image compression pipeline (target <50KB per image)
   - 5x5 grid layout with FREE center
   - Card ID placement (top left, format: "Card ID# XXXXX")
   - Progress reporting via callback
   - Worker pool for concurrent generation
   - Memory-efficient streaming (don't load all PDFs in RAM)

2. Image compression:
   - Resize to exact 150x150px per cell
   - Convert to JPEG quality 75-80
   - Optimize for file size while maintaining clarity
   - Target: <100KB per page, <2MB per 20-page PDF

3. Create `pdfgen_test.go` with:
   - Single card generation tests
   - Multi-page PDF tests
   - File size validation (<100KB per page)
   - Image compression quality tests
   - Batch generation tests (200 players × 10 games scenario)
   - Progress callback tests
   - Coverage >90%

**Example:**
```go
package pdfgen

import (
    "github.com/jung-kurt/gofpdf"
    "image"
)

type Generator struct {
    imageCache map[string][]byte
    workers    int
}

func NewGenerator(workers int) *Generator {
    return &Generator{
        imageCache: make(map[string][]byte),
        workers:    workers,
    }
}

func (g *Generator) GenerateCard(images []string, cardID string) ([]byte, error) {
    pdf := gofpdf.New("P", "mm", "Letter", "")
    pdf.AddPage()
    
    // Add card ID at top left
    pdf.SetFont("Arial", "B", 12)
    pdf.Cell(40, 10, "Card ID# "+cardID)
    
    // Create 5x5 grid
    cellSize := 35.0 // mm
    for row := 0; row < 5; row++ {
        for col := 0; col < 5; col++ {
            if row == 2 && col == 2 {
                // FREE center
                pdf.SetFillColor(200, 200, 200)
                pdf.Rect(x, y, cellSize, cellSize, "F")
                pdf.Text(x+cellSize/2, y+cellSize/2, "FREE")
            } else {
                // Compress and embed image
                imgData := g.compressImage(images[idx])
                pdf.RegisterImageReader(...)
            }
        }
    }
    
    return pdf.Output()
}

func (g *Generator) compressImage(path string) []byte {
    // Load image
    // Resize to 150x150px
    // Convert to JPEG quality 75
    // Return bytes
}

func (g *Generator) GenerateBatch(games int, players int, progress func(int, int)) error {
    // Create worker pool
    // Generate players × PDFs, each with games pages
    // Report progress
    // Stream to disk (don't hold all in memory)
}
```

---

## Dependencies to Add

```bash
cd /path/to/holiday-bin_go
go get github.com/mattn/go-sqlite3
go get github.com/jung-kurt/gofpdf
go get github.com/nfnt/resize
```

---

## Testing Commands

```bash
# Test each module
go test ./pkg/unsplash -v -cover
go test ./pkg/gallery -v -cover
go test ./pkg/pdfgen -v -cover

# Test all with coverage report
go test ./pkg/... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

---

## Success Criteria

- ✅ All modules compile without errors
- ✅ All tests pass
- ✅ Coverage >90% for each module
- ✅ PDF file size <100KB per page
- ✅ Batch generation handles 200 players × 10 games
- ✅ No memory leaks (test with large batches)

---

## Estimated Timeline

- 0-15 min: Unsplash client
- 15-35 min: Gallery management
- 35-60 min: PDF generation

**Deadline:** 60 minutes from start

---

**Start Command:**
```bash
cd holiday-bin_go
# Claude Code will auto-detect this file and execute tasks
```
