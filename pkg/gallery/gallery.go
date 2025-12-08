// Package gallery manages persisted image metadata and an in-memory LRU cache.
package gallery

import (
	"container/list"
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	_ "github.com/glebarez/sqlite"
)

const defaultCacheSize = 200

// TODO(codex): Reintroduce CGO-based sqlite3 driver selection with build tags when CGO
// builds are available; currently pinned to pure-Go driverName for portability in CI.
const driverName = "sqlite"

func openDatabase(dsn string) (*sql.DB, error) {
	return sql.Open(driverName, dsn)
}

// Image represents a stored image and its metadata.
type Image struct {
	ID         int64
	Filename   string
	URL        string
	Source     string
	Tags       []string
	Width      int
	Height     int
	FileSize   int64
	CreatedAt  time.Time
	LastUsedAt sql.NullTime
	UseCount   int
}

// Gallery holds the SQLite database and LRU cache.
type Gallery struct {
	db    *sql.DB
	cache *LRUCache
	mu    sync.RWMutex
}

// NewGallery opens/creates the SQLite database at the given path.
func NewGallery(dbPath string) (*Gallery, error) {
	db, err := openDatabase(dbPath)
	if err != nil {
		return nil, err
	}
	return newGalleryFromDB(db)
}

// NewGalleryWithDB constructs a gallery using an existing DB handle.
func NewGalleryWithDB(db *sql.DB) (*Gallery, error) {
	return newGalleryFromDB(db)
}

func newGalleryFromDB(db *sql.DB) (*Gallery, error) {
	g := &Gallery{
		db:    db,
		cache: NewLRUCache(defaultCacheSize),
	}
	if err := g.initSchema(); err != nil {
		return nil, err
	}
	return g, nil
}

// Close closes the underlying database.
func (g *Gallery) Close() error {
	return g.db.Close()
}

func (g *Gallery) initSchema() error {
	g.mu.Lock()
	defer g.mu.Unlock()

	schema := `
CREATE TABLE IF NOT EXISTS images (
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
CREATE INDEX IF NOT EXISTS idx_last_used ON images(last_used_at);
CREATE INDEX IF NOT EXISTS idx_source ON images(source);
`
	_, err := g.db.Exec(schema)
	return err
}

// AddImage inserts metadata into the database and populates the cache.
func (g *Gallery) AddImage(img Image) (int64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	tx, err := g.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(
		`INSERT INTO images (filename, url, source, tags, width, height, file_size, last_used_at, use_count) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		img.Filename,
		img.URL,
		img.Source,
		encodeTags(img.Tags),
		img.Width,
		img.Height,
		img.FileSize,
		nullTimeValue(img.LastUsedAt),
		img.UseCount,
	)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	img.ID = id
	g.cache.Add(img)
	return id, nil
}

// UpdateImage updates an existing record by ID.
func (g *Gallery) UpdateImage(img Image) error {
	if img.ID == 0 {
		return fmt.Errorf("missing image ID")
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	_, err := g.db.Exec(
		`UPDATE images SET filename=?, url=?, source=?, tags=?, width=?, height=?, file_size=?, last_used_at=?, use_count=? WHERE id=?`,
		img.Filename,
		img.URL,
		img.Source,
		encodeTags(img.Tags),
		img.Width,
		img.Height,
		img.FileSize,
		nullTimeValue(img.LastUsedAt),
		img.UseCount,
		img.ID,
	)
	if err != nil {
		return err
	}

	g.cache.Add(img)
	return nil
}

// DeleteImage removes an image by ID.
func (g *Gallery) DeleteImage(id int64) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	row := g.db.QueryRow(`SELECT filename FROM images WHERE id=?`, id)
	var filename string
	if err := row.Scan(&filename); err != nil {
		return err
	}

	if _, err := g.db.Exec(`DELETE FROM images WHERE id=?`, id); err != nil {
		return err
	}

	g.cache.Remove(filename)
	return nil
}

// GetByFilename returns image metadata by filename, consulting the cache first.
func (g *Gallery) GetByFilename(filename string) (Image, error) {
	if filename == "" {
		return Image{}, fmt.Errorf("filename required")
	}

	g.mu.RLock()
	if img, ok := g.cache.Get(filename); ok {
		g.mu.RUnlock()
		return img, nil
	}
	g.mu.RUnlock()

	g.mu.Lock()
	defer g.mu.Unlock()

	row := g.db.QueryRow(`SELECT id, filename, url, source, tags, width, height, file_size, created_at, last_used_at, use_count FROM images WHERE filename=?`, filename)
	img, err := scanImage(row)
	if err != nil {
		return Image{}, err
	}

	g.cache.Add(img)
	return img, nil
}

// GetByID fetches an image by database ID.
func (g *Gallery) GetByID(id int64) (Image, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	row := g.db.QueryRow(`SELECT id, filename, url, source, tags, width, height, file_size, created_at, last_used_at, use_count FROM images WHERE id=?`, id)
	return scanImage(row)
}

// Count returns the total number of images in the gallery
func (g *Gallery) Count() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	
	var count int
	err := g.db.QueryRow(`SELECT COUNT(*) FROM images`).Scan(&count)
	if err != nil {
		return 0
	}
	return count
}

// GetRandomImages fetches random images and updates usage metadata.
func (g *Gallery) GetRandomImages(count int) ([]Image, error) {
	if count <= 0 {
		return []Image{}, nil
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	tx, err := g.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	rows, err := tx.Query(`SELECT id, filename, url, source, tags, width, height, file_size, created_at, last_used_at, use_count FROM images ORDER BY RANDOM() LIMIT ?`, count)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	images := make([]Image, 0, count)
	now := time.Now()

	for rows.Next() {
		var img Image
		var tagsJSON string
		if err := rows.Scan(
			&img.ID, &img.Filename, &img.URL, &img.Source, &tagsJSON,
			&img.Width, &img.Height, &img.FileSize, &img.CreatedAt, &img.LastUsedAt, &img.UseCount,
		); err != nil {
			return nil, err
		}
		img.Tags = decodeTags(tagsJSON)
		img.UseCount++
		img.LastUsedAt = sql.NullTime{Time: now, Valid: true}
		images = append(images, img)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for _, img := range images {
		if _, err := tx.Exec(`UPDATE images SET last_used_at=?, use_count=? WHERE id=?`, img.LastUsedAt.Time, img.UseCount, img.ID); err != nil {
			return nil, err
		}
		g.cache.Add(img)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return images, nil
}

// RefreshGallery deletes the oldest 20 images and inserts the provided set.
func (g *Gallery) RefreshGallery(newImages []Image) error {
	if len(newImages) == 0 {
		return nil
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	tx, err := g.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	rows, err := tx.Query(`SELECT id, filename FROM images ORDER BY COALESCE(last_used_at, created_at) ASC LIMIT 20`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var ids []int64
	var filenames []string
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return err
		}
		ids = append(ids, id)
		filenames = append(filenames, name)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, id := range ids {
		if _, err := tx.Exec(`DELETE FROM images WHERE id=?`, id); err != nil {
			return err
		}
	}
	for _, name := range filenames {
		g.cache.Remove(name)
	}

	for i := range newImages {
		img := newImages[i]
		res, err := tx.Exec(
			`INSERT INTO images (filename, url, source, tags, width, height, file_size, last_used_at, use_count) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			img.Filename,
			img.URL,
			img.Source,
			encodeTags(img.Tags),
			img.Width,
			img.Height,
			img.FileSize,
			nullTimeValue(img.LastUsedAt),
			img.UseCount,
		)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		img.ID = id
		g.cache.Add(img)
	}

	return tx.Commit()
}

// LRUCache keeps a fixed number of most-recently-used images in memory.
type LRUCache struct {
	capacity int
	ll       *list.List
	items    map[string]*list.Element
	mu       sync.Mutex
}

type cacheEntry struct {
	key   string
	value Image
}

// NewLRUCache constructs an LRU cache with the provided capacity.
func NewLRUCache(capacity int) *LRUCache {
	if capacity <= 0 {
		capacity = defaultCacheSize
	}
	return &LRUCache{
		capacity: capacity,
		ll:       list.New(),
		items:    make(map[string]*list.Element),
	}
}

// Get returns a cached image if present, marking it as most recently used.
func (c *LRUCache) Get(key string) (Image, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.items[key]; ok {
		c.ll.MoveToFront(el)
		return el.Value.(cacheEntry).value, true
	}
	return Image{}, false
}

// Add inserts or updates a cached entry, evicting LRU entries when necessary.
func (c *LRUCache) Add(img Image) *Image {
	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.items[img.Filename]; ok {
		el.Value = cacheEntry{key: img.Filename, value: img}
		c.ll.MoveToFront(el)
		return nil
	}

	el := c.ll.PushFront(cacheEntry{key: img.Filename, value: img})
	c.items[img.Filename] = el

	if c.ll.Len() > c.capacity {
		return c.evict()
	}
	return nil
}

// Remove deletes a key from the cache.
func (c *LRUCache) Remove(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.items[key]; ok {
		c.ll.Remove(el)
		delete(c.items, key)
	}
}

// Len returns the current cache size.
func (c *LRUCache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ll.Len()
}

func (c *LRUCache) evict() *Image {
	el := c.ll.Back()
	if el == nil {
		return nil
	}
	c.ll.Remove(el)
	entry := el.Value.(cacheEntry)
	delete(c.items, entry.key)
	return &entry.value
}

func encodeTags(tags []string) string {
	if tags == nil {
		return "[]"
	}
	data, err := json.Marshal(tags)
	if err != nil {
		return "[]"
	}
	return string(data)
}

func decodeTags(raw string) []string {
	if raw == "" {
		return []string{}
	}
	var tags []string
	if err := json.Unmarshal([]byte(raw), &tags); err != nil {
		return []string{}
	}
	return tags
}

func scanImage(scanner interface{ Scan(dest ...any) error }) (Image, error) {
	var img Image
	var tagsJSON string
	if err := scanner.Scan(
		&img.ID,
		&img.Filename,
		&img.URL,
		&img.Source,
		&tagsJSON,
		&img.Width,
		&img.Height,
		&img.FileSize,
		&img.CreatedAt,
		&img.LastUsedAt,
		&img.UseCount,
	); err != nil {
		return Image{}, err
	}
	img.Tags = decodeTags(tagsJSON)
	return img, nil
}

func nullTimeValue(nt sql.NullTime) any {
	if nt.Valid {
		return nt.Time
	}
	return nil
}
