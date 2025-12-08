# Holiday Bingo - Development TODO

## ✅ Completed Modules

- [x] Project structure and organization
- [x] GitHub Actions workflow (automated Windows builds)
- [x] GitHub Copilot instructions (full automation)
- [x] Card ID Generator (`pkg/cardgen`) - 90.6% coverage
- [x] Game Engine (`pkg/gameengine`) - 93.0% coverage
- [x] Comprehensive README and documentation
- [x] 40 AI-generated winter holiday images

## 🔄 In Progress / To Complete

### Phase 1: Core Backend Modules

#### pkg/unsplash - Unsplash API Client
**Priority:** HIGH
**Estimated Effort:** 4-6 hours

**Requirements:**
- [ ] Create `unsplash.go` with API client struct
- [ ] Implement `SearchPhotos(query string, page int) ([]Photo, error)`
- [ ] Implement rate limit tracking (X-Ratelimit-Remaining header)
- [ ] Implement exponential backoff for 429 responses
- [ ] Implement concurrent image downloads (worker pool, 10-20 workers)
- [ ] Implement image validation (MIME type, dimensions, file size)
- [ ] Create `unsplash_test.go` with mocked API responses
- [ ] Test rate limit handling
- [ ] Test retry logic
- [ ] Test concurrent downloads
- [ ] Achieve >90% test coverage

**API Details:**
- Endpoint: `GET https://api.unsplash.com/search/photos`
- Auth: `Authorization: Client-ID {ACCESS_KEY}`
- Parameters: `query`, `page`, `per_page` (max 30), `orientation=squarish`
- Rate Limit: 50/hour (demo), 5000/hour (production)

**Reference:**
- See `/home/ubuntu/unsplash-api-research.md` for complete API documentation
- Use `crypto/rand` for secure randomness
- Use `sync.Pool` for buffer reuse

#### pkg/gallery - Image Gallery Management
**Priority:** HIGH
**Estimated Effort:** 6-8 hours

**Requirements:**
- [ ] Create `gallery.go` with Gallery struct
- [ ] Implement SQLite database schema for image metadata
- [ ] Implement `Add(image Image) error`
- [ ] Implement `Remove(id string) error`
- [ ] Implement `List() ([]Image, error)`
- [ ] Implement `GetRandom(count int) ([]Image, error)`
- [ ] Implement `RefreshOldest(count int) error` - replace oldest N images
- [ ] Implement LRU cache eviction logic
- [ ] Implement concurrent read/write safety (sync.RWMutex)
- [ ] Create `gallery_test.go` with comprehensive tests
- [ ] Test CRUD operations
- [ ] Test cache eviction
- [ ] Test concurrent access
- [ ] Achieve >90% test coverage

**Database Schema:**
```sql
CREATE TABLE images (
    id TEXT PRIMARY KEY,
    unsplash_id TEXT UNIQUE,
    file_path TEXT NOT NULL,
    photographer_name TEXT,
    photographer_username TEXT,
    photographer_url TEXT,
    width INTEGER,
    height INTEGER,
    file_size INTEGER,
    downloaded_at TIMESTAMP,
    last_accessed TIMESTAMP,
    tags TEXT -- JSON array
);
```

**Reference:**
- Use `github.com/mattn/go-sqlite3` for SQLite
- Store images in `./data/images/` directory
- Maintain 200 images maximum

#### pkg/pdfgen - PDF Generation with Compression
**Priority:** HIGH
**Estimated Effort:** 8-10 hours

**Requirements:**
- [ ] Create `pdfgen.go` with PDFGenerator struct
- [ ] Implement `GenerateCard(images []string, cardID string) ([]byte, error)`
- [ ] Implement `GenerateBatch(games int, players int) ([]string, error)`
- [ ] Implement image compression pipeline:
  - Resize to 150x150px per cell
  - Convert to JPEG quality 75-80
  - Target <50KB per image
- [ ] Implement streaming PDF generation (don't load all in memory)
- [ ] Implement concurrent generation with worker pool
- [ ] Implement progress reporting via channel
- [ ] Use card template from `/home/ubuntu/holiday-bingo-beta/pkg/cardgen/templates/card_template.html`
- [ ] Create `pdfgen_test.go` with comprehensive tests
- [ ] Test single card generation
- [ ] Test multi-page PDFs
- [ ] Test file size validation (<100KB per page)
- [ ] Test compression quality
- [ ] Benchmark performance (target <500ms per card)
- [ ] Achieve >90% test coverage

**PDF Layout:**
- 5x5 grid
- Center cell: "FREE"
- Card ID in top-left: "Card ID# XXXXX"
- Images: 150x150px each
- Page size: Letter (8.5" × 11")

**Libraries:**
- `github.com/jung-kurt/gofpdf` for PDF generation
- `github.com/nfnt/resize` for image resizing
- `image/jpeg` for compression

**Performance Target:**
- Single card: <500ms
- 200 cards: <2 minutes
- Memory usage: <300MB during generation

### Phase 2: Frontend Development

#### frontend/src/components - React Components
**Priority:** HIGH
**Estimated Effort:** 10-12 hours

**Components to Create:**
- [ ] `BingoCard.tsx` - 5x5 grid display
- [ ] `GameControls.tsx` - Next/Pause/Resume buttons
- [ ] `ImageShelf.tsx` - Horizontal scrollable carousel
- [ ] `SettingsPanel.tsx` - Drawer-style settings
- [ ] `GameSetupPanel.tsx` - Drawer-style game configuration
- [ ] `PatternSelector.tsx` - Graphical pattern picker
- [ ] `UnsplashPanel.tsx` - API configuration and visual selector
- [ ] `GalleryEditor.tsx` - Image management UI
- [ ] `PDFGenerator.tsx` - Card generation UI
- [ ] `ErrorReporter.tsx` - GitHub issue creation

**Styling:**
- Use Tailwind CSS
- Follow shadcn/ui patterns
- Glassmorphism design (from web version)
- Winter-themed colors
- Responsive layout

**State Management:**
- Use React hooks (useState, useEffect, useContext)
- Create custom hooks for game state
- Implement optimistic updates where appropriate

#### frontend/src/pages - Page Components
**Priority:** MEDIUM
**Estimated Effort:** 4-6 hours

**Pages to Create:**
- [ ] `Home.tsx` - Landing page with game start
- [ ] `HostGame.tsx` - Main gameplay interface
- [ ] `Settings.tsx` - Settings management
- [ ] `GameSetup.tsx` - Game configuration

### Phase 3: Integration & Testing

#### Wails Integration
**Priority:** HIGH
**Estimated Effort:** 6-8 hours

**Requirements:**
- [ ] Create `wails.json` configuration
- [ ] Create `main.go` with Wails app initialization
- [ ] Bind Go functions to frontend
- [ ] Implement frontend/backend communication
- [ ] Test on Windows 11
- [ ] Create installer/packaging

#### Integration Tests
**Priority:** MEDIUM
**Estimated Effort:** 4-6 hours

**Requirements:**
- [ ] Create `integration_test.go`
- [ ] Test full game workflow
- [ ] Test Unsplash → Gallery → Game flow
- [ ] Test PDF generation end-to-end
- [ ] Test error scenarios

### Phase 4: Documentation & Polish

#### Documentation
**Priority:** MEDIUM
**Estimated Effort:** 3-4 hours

**Requirements:**
- [ ] Create `docs/ARCHITECTURE.md`
- [ ] Create `docs/API.md`
- [ ] Create `docs/CONTRIBUTING.md`
- [ ] Create `docs/TESTING.md`
- [ ] Create `docs/DEPLOYMENT.md`
- [ ] Add module-level README files
- [ ] Add inline code documentation

#### Polish & Optimization
**Priority:** LOW
**Estimated Effort:** 2-3 hours

**Requirements:**
- [ ] Optimize performance bottlenecks
- [ ] Add loading states and progress indicators
- [ ] Improve error messages
- [ ] Add keyboard shortcuts
- [ ] Add accessibility features

## 🚀 Future Enhancements

### Version 2.0 Features
- [ ] Multi-language support
- [ ] Custom image upload
- [ ] Pattern designer (custom shapes)
- [ ] Sound effects and music
- [ ] Leaderboard and statistics
- [ ] Export game history
- [ ] Cloud sync for settings
- [ ] Mobile app version

### Performance Improvements
- [ ] Image preloading
- [ ] Lazy loading for large galleries
- [ ] Service worker for offline support
- [ ] WebAssembly for PDF generation

### Advanced Features
- [ ] AI-powered image categorization
- [ ] Automatic duplicate detection
- [ ] Batch image processing
- [ ] Advanced pattern matching
- [ ] Tournament mode

## 📊 Success Metrics

**Code Quality:**
- [ ] >90% test coverage across all modules
- [ ] Zero linter warnings
- [ ] Zero security vulnerabilities
- [ ] All benchmarks meet performance targets

**User Experience:**
- [ ] <2s application startup time
- [ ] <500ms image switching
- [ ] <2min PDF generation (200 cards)
- [ ] <100MB memory usage (idle)

**Automation:**
- [ ] GitHub Actions builds pass
- [ ] Automated releases working
- [ ] Copilot auto-fixes functional
- [ ] Error reporting integrated

## 🛠️ Development Commands

```bash
# Run all tests
go test ./... -v -cover

# Run specific module tests
go test ./pkg/unsplash -v

# Run benchmarks
go test ./pkg/pdfgen -bench=. -benchmem

# Build for Windows
GOOS=windows GOARCH=amd64 go build -o holiday-bingo.exe ./cmd/main.go

# Run with hot reload
air

# Generate coverage report
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## 📝 Notes for GitHub Copilot

When implementing the remaining modules:

1. **Follow existing patterns** from `pkg/cardgen` and `pkg/gameengine`
2. **Maintain >90% test coverage** for all modules
3. **Use table-driven tests** for comprehensive scenarios
4. **Add benchmarks** for performance-critical functions
5. **Document all exported functions** with Godoc comments
6. **Handle errors gracefully** with context-rich messages
7. **Use concurrent patterns** where appropriate (worker pools, channels)
8. **Validate inputs** thoroughly
9. **Add integration tests** after unit tests pass
10. **Update this TODO** as tasks are completed

## 🎯 Priority Order

1. **Unsplash API Client** - Needed for gallery refresh
2. **Gallery Management** - Core functionality
3. **PDF Generation** - Critical for card distribution
4. **Frontend Components** - User interface
5. **Wails Integration** - Native app packaging
6. **Documentation** - Final polish

---

**Last Updated:** 2025-12-07
**Estimated Total Remaining Effort:** 50-65 hours
**Target Completion:** GitHub Copilot automation
