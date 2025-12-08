# Holiday Bingo Backend Architecture

## Module Overview & Data Flow

```
┌─────────────┐         ┌──────────────┐         ┌──────────────┐
│  Unsplash   │         │   Gallery    │         │  PDFGen      │
│  API Client │────────▶│   (SQLite)   │────────▶│  (PDF Writer)│
│             │         │   + LRU      │         │              │
└─────────────┘         └──────────────┘         └──────────────┘
     │                         │                         │
     │                         │                         │
  Downloads images      Caches 200 images        Compresses & grids
  with rate limit       + evicts oldest           images in batches
  & retry logic         on refresh
```

## 1. pkg/unsplash - Unsplash API Client

### Key Data Structures
```go
type Client struct {
    apiKey     string
    httpClient *http.Client
    rateLimit  *RateLimiter
}

type Photo struct {
    ID       string
    URL      string
    Width    int
    Height   int
    Tags     []string
}
```

### Key Functions
- `NewClient(apiKey string) *Client`
- `SearchPhotos(ctx, query string, perPage int) ([]Photo, error)`
- `DownloadImage(url string) ([]byte, error)`
- `DownloadBatch(urls []string, workers int) ([][]byte, error)`

### Rate Limiting
- Demo: 50 req/hour
- Production: 5000 req/hour
- Token bucket pattern with exponential backoff

---

## 2. pkg/gallery - SQLite Gallery Management

### Key Data Structures
```go
type Gallery struct {
    db    *sql.DB
    cache *LRUCache    // 200 items max
    mu    sync.RWMutex
}

type Image struct {
    ID        int64
    Filename  string
    URL       string
    Source    string  // "ai_generated" | "unsplash"
    Tags      []string
    Width, Height int
    FileSize  int64
    LastUsedAt time.Time
    UseCount  int
}
```

### SQLite Schema
```sql
CREATE TABLE images (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    filename TEXT NOT NULL UNIQUE,
    url TEXT NOT NULL,
    source TEXT,
    tags TEXT,
    width INTEGER, height INTEGER,
    file_size INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_used_at TIMESTAMP,
    use_count INTEGER DEFAULT 0
);
```

### Key Functions
- `NewGallery(dbPath string) (*Gallery, error)`
- `AddImage(img Image) error`
- `GetRandomImages(count int) ([]Image, error)`
- `RefreshGallery(newImages []Image) error` - Delete oldest 20, add new

---

## 3. pkg/pdfgen - PDF Generation

### Key Data Structures
```go
type Generator struct {
    workers      int
    imageCache   map[string][]byte
    outputDir    string
}

type CompressionConfig struct {
    TargetSize   int    // <50KB per image
    JPEGQuality  int    // 75-80
    ResizeWidth  int    // 150px
    ResizeHeight int    // 150px
}
```

### Key Functions
- `NewGenerator(workers int, outDir string) *Generator`
- `GenerateCard(images []string, cardID string) ([]byte, error)`
- `GenerateBatch(specs []CardSpec, progress func(...)) ([]string, error)`
- `compressImage(path string) ([]byte, error)`

### PDF Layout
- Letter size: 8.5" × 11"
- 5×5 grid with FREE center cell
- Cell size: ~35mm × 35mm
- Images: 150×150px, <50KB each
- Target: <100KB per page

---

## Quality Requirements

### Testing
- Each module: >90% test coverage
- All tests must pass
- Integration tests required

### Performance
- PDF file size: <100KB per page
- Concurrent downloads: Worker pool pattern
- LRU cache: 200 images max

### Security
- No SQL injection (use prepared statements)
- Input validation on all external data
- Rate limiting to prevent abuse
