package gallery

import (
	"database/sql"
	"fmt"
	"sync"
	"testing"
	"time"
)

func newTestGallery(t *testing.T) *Gallery {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory db: %v", err)
	}
	g, err := NewGalleryWithDB(db)
	if err != nil {
		t.Fatalf("failed to init gallery: %v", err)
	}
	return g
}

func TestInitAndCRUD(t *testing.T) {
	g := newTestGallery(t)
	defer g.Close()

	img := Image{
		Filename: "test.png",
		URL:      "http://example.com/test.png",
		Source:   "unsplash",
		Tags:     []string{"snow", "tree"},
		Width:    100,
		Height:   200,
		FileSize: 1234,
	}

	id, err := g.AddImage(img)
	if err != nil {
		t.Fatalf("AddImage failed: %v", err)
	}

	loaded, err := g.GetByFilename("test.png")
	if err != nil {
		t.Fatalf("GetByFilename failed: %v", err)
	}
	if loaded.ID != id || loaded.Source != img.Source || len(loaded.Tags) != 2 {
		t.Fatalf("unexpected loaded image: %+v", loaded)
	}

	loaded.Source = "ai_generated"
	loaded.UseCount = 5
	if err := g.UpdateImage(loaded); err != nil {
		t.Fatalf("UpdateImage failed: %v", err)
	}

	updated, err := g.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if updated.Source != "ai_generated" || updated.UseCount != 5 {
		t.Fatalf("update not persisted: %+v", updated)
	}

	if err := g.DeleteImage(id); err != nil {
		t.Fatalf("DeleteImage failed: %v", err)
	}
	if _, err := g.GetByID(id); err == nil {
		t.Fatalf("expected error after delete, got nil")
	}
}

func TestLRUCacheEviction(t *testing.T) {
	cache := NewLRUCache(2)
	cache.Add(Image{Filename: "a"})
	cache.Add(Image{Filename: "b"})
	if cache.Len() != 2 {
		t.Fatalf("expected len 2, got %d", cache.Len())
	}

	if _, ok := cache.Get("a"); !ok {
		t.Fatalf("expected to find key a")
	}
	cache.Add(Image{Filename: "c"})

	if cache.Len() != 2 {
		t.Fatalf("expected len 2 after eviction, got %d", cache.Len())
	}
	if _, ok := cache.Get("b"); ok {
		t.Fatalf("expected key b to be evicted")
	}
	if _, ok := cache.Get("c"); !ok {
		t.Fatalf("expected key c present")
	}
}

func TestRefreshGalleryReplacesOldest(t *testing.T) {
	g := newTestGallery(t)
	defer g.Close()

	now := time.Now()
	for i := 0; i < 25; i++ {
		img := Image{
			Filename: fmt.Sprintf("old-%02d.png", i),
			URL:      "http://example.com/img.png",
			Width:    10,
			Height:   10,
		}
		if _, err := g.AddImage(img); err != nil {
			t.Fatalf("failed to add seed image %d: %v", i, err)
		}
		// Stagger last_used_at so ordering is deterministic.
		offset := time.Duration(i) * time.Minute
		if _, err := g.db.Exec(`UPDATE images SET last_used_at=? WHERE filename=?`, now.Add(-offset), img.Filename); err != nil {
			t.Fatalf("failed to update timestamp: %v", err)
		}
	}

	newImages := make([]Image, 20)
	for i := 0; i < 20; i++ {
		newImages[i] = Image{
			Filename: fmt.Sprintf("new-%02d.png", i),
			URL:      "http://example.com/new.png",
			Width:    20,
			Height:   20,
			Source:   "unsplash",
		}
	}

	if err := g.RefreshGallery(newImages); err != nil {
		t.Fatalf("RefreshGallery failed: %v", err)
	}

	rows, err := g.db.Query(`SELECT filename FROM images`)
	if err != nil {
		t.Fatalf("query failed: %v", err)
	}
	defer rows.Close()

	names := make(map[string]bool)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan failed: %v", err)
		}
		names[name] = true
	}
	if len(names) != 25 {
		t.Fatalf("expected 25 records, got %d", len(names))
	}

	for i := 0; i < 20; i++ {
		if names[fmt.Sprintf("old-%02d.png", i)] {
			t.Fatalf("old image %02d should have been replaced", i)
		}
		if !names[fmt.Sprintf("new-%02d.png", i)] {
			t.Fatalf("new image %02d missing", i)
		}
	}
	for i := 20; i < 25; i++ {
		if !names[fmt.Sprintf("old-%02d.png", i)] {
			t.Fatalf("recent image %02d should remain", i)
		}
	}
}

func TestGetRandomImagesUpdatesUsage(t *testing.T) {
	g := newTestGallery(t)
	defer g.Close()

	for i := 0; i < 10; i++ {
		img := Image{
			Filename: fmt.Sprintf("rand-%d.png", i),
			URL:      "http://example.com/rand.png",
			Width:    10,
			Height:   10,
		}
		if _, err := g.AddImage(img); err != nil {
			t.Fatalf("failed to add image: %v", err)
		}
	}

	images, err := g.GetRandomImages(3)
	if err != nil {
		t.Fatalf("GetRandomImages failed: %v", err)
	}
	if len(images) != 3 {
		t.Fatalf("expected 3 images, got %d", len(images))
	}
	for _, img := range images {
		if img.UseCount != 1 || !img.LastUsedAt.Valid {
			t.Fatalf("usage not updated for %s: %+v", img.Filename, img)
		}
	}
}

func TestConcurrentAccess(t *testing.T) {
	g := newTestGallery(t)
	defer g.Close()

	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			img := Image{
				Filename: fmt.Sprintf("concurrent-%d.png", idx),
				URL:      "http://example.com/concurrent.png",
				Width:    10,
				Height:   10,
			}
			if _, err := g.AddImage(img); err != nil {
				t.Errorf("AddImage failed: %v", err)
			}
		}(i)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := 0; j < 5; j++ {
			if _, err := g.GetRandomImages(2); err != nil {
				t.Errorf("GetRandomImages failed: %v", err)
			}
		}
	}()

	wg.Wait()

	count := 0
	rows, err := g.db.Query(`SELECT COUNT(*) FROM images`)
	if err != nil {
		t.Fatalf("count query failed: %v", err)
	}
	defer rows.Close()
	if rows.Next() {
		if err := rows.Scan(&count); err != nil {
			t.Fatalf("scan failed: %v", err)
		}
	}
	if count < 10 {
		t.Fatalf("expected at least 10 records, got %d", count)
	}
}
