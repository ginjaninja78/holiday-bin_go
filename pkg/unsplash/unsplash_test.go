package unsplash

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type fakeClock struct {
	current time.Time
}

func (f *fakeClock) Now() time.Time {
	return f.current
}

func (f *fakeClock) Sleep(d time.Duration) {
	f.current = f.current.Add(d)
}

func TestSearchPhotosSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.RawQuery, "query=snow") {
			t.Fatalf("expected query parameter present, got %s", r.URL.RawQuery)
		}
		if header := r.Header.Get("Authorization"); header != "Client-ID test-key" {
			t.Fatalf("expected auth header, got %s", header)
		}
		fmt.Fprint(w, `{"results":[{"id":"abc","width":100,"height":200,"urls":{"small":"s"}}]}`)
	}))
	defer server.Close()

	client := NewClient("test-key", WithBaseURL(server.URL))
	client.rateLimiter = NewRateLimiter(100, time.Millisecond)

	photos, err := client.SearchPhotos(context.Background(), "snow", 5)
	if err != nil {
		t.Fatalf("SearchPhotos returned error: %v", err)
	}
	if len(photos) != 1 || photos[0].ID != "abc" {
		t.Fatalf("unexpected photo result: %+v", photos)
	}
}

func TestSearchPhotosRateLimited(t *testing.T) {
	clock := &fakeClock{current: time.Now()}
	rl := NewRateLimiter(1, time.Second)
	rl.now = clock.Now
	rl.sleep = clock.Sleep

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"results":[{"id":"abc","urls":{}}]}`)
	}))
	defer server.Close()

	client := NewClient("key", WithBaseURL(server.URL), WithRateLimiter(rl))
	client.sleep = func(time.Duration) {}

	_, err := client.SearchPhotos(context.Background(), "first", 1)
	if err != nil {
		t.Fatalf("first call unexpected error: %v", err)
	}
	start := clock.current
	_, err = client.SearchPhotos(context.Background(), "second", 1)
	if err != nil {
		t.Fatalf("second call unexpected error: %v", err)
	}

	if clock.current.Sub(start) < time.Second {
		t.Fatalf("expected rate limiter to wait at least a second, advanced only %s", clock.current.Sub(start))
	}
}

func TestDownloadImageValidation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, "not an image")
	}))
	defer server.Close()

	client := NewClient("key", WithBaseURL(server.URL))
	client.rateLimiter = NewRateLimiter(10, time.Millisecond)
	_, err := client.DownloadImage(context.Background(), server.URL)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "content type") {
		t.Fatalf("expected content type error, got %v", err)
	}
}

func TestDownloadImageSizeLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		payload := strings.Repeat("x", 200)
		fmt.Fprint(w, payload)
	}))
	defer server.Close()

	client := NewClient("key", WithBaseURL(server.URL))
	client.maxImageBytes = 100
	client.rateLimiter = NewRateLimiter(10, time.Millisecond)

	_, err := client.DownloadImage(context.Background(), server.URL)
	if err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("expected size limit error, got %v", err)
	}
}

func TestDownloadImagesConcurrent(t *testing.T) {
	img := mustBuildImage()
	var active int32
	var peak int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cur := atomic.AddInt32(&active, 1)
		for {
			old := atomic.LoadInt32(&peak)
			if cur <= old {
				break
			}
			if atomic.CompareAndSwapInt32(&peak, old, cur) {
				break
			}
		}
		defer atomic.AddInt32(&active, -1)
		w.Header().Set("Content-Type", "image/png")
		time.Sleep(20 * time.Millisecond)
		w.Write(img)
	}))
	defer server.Close()

	urls := []string{
		server.URL + "/1",
		server.URL + "/2",
		server.URL + "/3",
		server.URL + "/4",
		server.URL + "/5",
	}

	client := NewClient("key", WithBaseURL(server.URL), WithDownloadWorkers(2))
	client.rateLimiter = NewRateLimiter(100, time.Millisecond)

	results, err := client.DownloadImages(context.Background(), urls)
	if err != nil {
		t.Fatalf("DownloadImages returned error: %v", err)
	}
	if len(results) != len(urls) {
		t.Fatalf("expected %d results, got %d", len(urls), len(results))
	}
	if peak > 2 {
		t.Fatalf("expected worker pool to cap concurrency at 2, saw %d", peak)
	}
}

func TestRetryLogic(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, `{"results":[{"id":"final","urls":{"small":"s"}}]}`)
	}))
	defer server.Close()

	client := NewClient("key", WithBaseURL(server.URL))
	client.sleep = func(time.Duration) {}
	client.rateLimiter = NewRateLimiter(100, time.Millisecond)

	photos, err := client.SearchPhotos(context.Background(), "snow", 1)
	if err != nil {
		t.Fatalf("expected retry to succeed, got error: %v", err)
	}
	if attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts)
	}
	if photos[0].ID != "final" {
		t.Fatalf("unexpected photo ID: %s", photos[0].ID)
	}
}

func mustBuildImage() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}
