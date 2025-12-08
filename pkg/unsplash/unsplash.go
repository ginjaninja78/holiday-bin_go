// Package unsplash provides a minimal Unsplash API client with rate limiting,
// retry/backoff logic, and concurrent download helpers.
package unsplash

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultDemoRateLimit matches the demo key allocation (50 requests/hour).
	DefaultDemoRateLimit = 50
	// DefaultProductionRateLimit matches the production allocation (5000 requests/hour).
	DefaultProductionRateLimit = 5000

	defaultWindow         = time.Hour
	defaultBackoff        = 200 * time.Millisecond
	defaultMaxRetries     = 3
	defaultDownloadWorker = 4
	maxImageBytes         = int64(10 * 1024 * 1024) // 10MB safety cap
)

// PhotoURLs captures the common URL shapes returned by Unsplash.
type PhotoURLs struct {
	Raw     string `json:"raw"`
	Full    string `json:"full"`
	Regular string `json:"regular"`
	Small   string `json:"small"`
	Thumb   string `json:"thumb"`
}

// Photo is a subset of the Unsplash photo payload.
type Photo struct {
	ID             string    `json:"id"`
	Description    string    `json:"description"`
	AltDescription string    `json:"alt_description"`
	Width          int       `json:"width"`
	Height         int       `json:"height"`
	URLs           PhotoURLs `json:"urls"`
}

type searchResponse struct {
	Results []Photo `json:"results"`
}

// RateLimiter enforces a max number of requests within a time window.
type RateLimiter struct {
	limit    int
	window   time.Duration
	mu       sync.Mutex
	requests []time.Time
	now      func() time.Time
	sleep    func(time.Duration)
}

// NewRateLimiter builds a rate limiter with overridable time functions for testing.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		limit:    limit,
		window:   window,
		now:      time.Now,
		sleep:    time.Sleep,
		requests: make([]time.Time, 0, limit),
	}
}

// Wait blocks until the next request is allowed or the context is cancelled.
func (r *RateLimiter) Wait(ctx context.Context) error {
	wait := r.nextWait()
	if wait <= 0 {
		return nil
	}

	done := make(chan struct{})
	go func(d time.Duration) {
		r.sleep(d)
		close(done)
	}(wait)

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return nil
	}
}

func (r *RateLimiter) nextWait() time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := r.now()
	cutoff := now.Add(-r.window)

	// Drop requests outside the current window.
	idx := 0
	for _, ts := range r.requests {
		if ts.After(cutoff) {
			r.requests[idx] = ts
			idx++
		}
	}
	r.requests = r.requests[:idx]

	if len(r.requests) < r.limit {
		r.requests = append(r.requests, now)
		return 0
	}

	earliest := r.requests[0]
	wait := earliest.Add(r.window).Sub(now)

	// Reserve the slot in the future to keep ordering predictable.
	r.requests = append(r.requests[1:], earliest.Add(r.window))
	return wait
}

// Client is a lightweight Unsplash API client.
type Client struct {
	apiKey          string
	baseURL         string
	httpClient      *http.Client
	rateLimiter     *RateLimiter
	maxRetries      int
	backoff         time.Duration
	downloadWorkers int
	maxImageBytes   int64
	sleep           func(time.Duration)
}

// Option allows customizing the client.
type Option func(*Client)

// WithHTTPClient overrides the default HTTP client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithBaseURL overrides the Unsplash API base URL (useful for testing).
func WithBaseURL(url string) Option {
	return func(c *Client) {
		if url != "" {
			c.baseURL = strings.TrimRight(url, "/")
		}
	}
}

// WithRateLimiter replaces the default rate limiter.
func WithRateLimiter(rl *RateLimiter) Option {
	return func(c *Client) {
		if rl != nil {
			c.rateLimiter = rl
		}
	}
}

// WithRetry configures retry attempts and base backoff.
func WithRetry(maxRetries int, backoff time.Duration) Option {
	return func(c *Client) {
		if maxRetries >= 0 {
			c.maxRetries = maxRetries
		}
		if backoff > 0 {
			c.backoff = backoff
		}
	}
}

// WithDownloadWorkers sets the worker count for concurrent downloads.
func WithDownloadWorkers(workers int) Option {
	return func(c *Client) {
		if workers > 0 {
			c.downloadWorkers = workers
		}
	}
}

// NewClient constructs an Unsplash client with sensible defaults.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:          apiKey,
		baseURL:         "https://api.unsplash.com",
		httpClient:      &http.Client{Timeout: 30 * time.Second},
		rateLimiter:     NewRateLimiter(DefaultDemoRateLimit, defaultWindow),
		maxRetries:      defaultMaxRetries,
		backoff:         defaultBackoff,
		downloadWorkers: defaultDownloadWorker,
		maxImageBytes:   maxImageBytes,
		sleep:           time.Sleep,
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}
// HasKey returns true if the client has an API key configured
func (c *Client) HasKey() bool {
return c.apiKey != ""
}

// SearchPhotos queries Unsplash for photos matching the query.
func (c *Client) SearchPhotos(ctx context.Context, query string, perPage int) ([]Photo, error) {
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("query cannot be empty")
	}

	if perPage <= 0 {
		perPage = 10
	}
	if perPage > 50 {
		perPage = 50
	}

	url := fmt.Sprintf("%s/search/photos?query=%s&per_page=%d", c.baseURL, urlQueryEscape(query), perPage)

	resp, err := c.doRequest(ctx, http.MethodGet, url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("unsplash search failed: status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var result searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result.Results, nil
}

// DownloadImage fetches an image and validates its size and dimensions.
func (c *Client) DownloadImage(ctx context.Context, url string) ([]byte, error) {
	if strings.TrimSpace(url) == "" {
		return nil, fmt.Errorf("url cannot be empty")
	}

	resp, err := c.doRequest(ctx, http.MethodGet, url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("download failed: status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, c.maxImageBytes+1))
	if err != nil {
		return nil, fmt.Errorf("failed to read body: %w", err)
	}
	if int64(len(data)) > c.maxImageBytes {
		return nil, fmt.Errorf("image exceeds max size of %d bytes", c.maxImageBytes)
	}

	contentType := http.DetectContentType(data)
	if !strings.HasPrefix(contentType, "image/") {
		return nil, fmt.Errorf("invalid content type: %s", contentType)
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("invalid image data: %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, fmt.Errorf("invalid image dimensions: %dx%d", cfg.Width, cfg.Height)
	}

	return data, nil
}

// DownloadImages downloads images concurrently using a worker pool.
func (c *Client) DownloadImages(ctx context.Context, urls []string) (map[string][]byte, error) {
	results := make(map[string][]byte)
	if len(urls) == 0 {
		return results, nil
	}

	workerCount := c.downloadWorkers
	if workerCount <= 0 {
		workerCount = 1
	}

	jobs := make(chan string)
	errCh := make(chan error, len(urls))
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for u := range jobs {
				data, err := c.DownloadImage(ctx, u)
				if err != nil {
					errCh <- fmt.Errorf("%s: %w", u, err)
					continue
				}
				mu.Lock()
				results[u] = data
				mu.Unlock()
			}
		}()
	}

	for _, u := range urls {
		select {
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return results, ctx.Err()
		case jobs <- u:
		}
	}

	close(jobs)
	wg.Wait()
	close(errCh)

	if len(errCh) > 0 {
		var msgs []string
		for err := range errCh {
			msgs = append(msgs, err.Error())
		}
		return results, fmt.Errorf("one or more downloads failed: %s", strings.Join(msgs, "; "))
	}

	return results, nil
}

func (c *Client) doRequest(ctx context.Context, method, url string) (*http.Response, error) {
	var lastErr error
	backoff := c.backoff

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if err := c.rateLimiter.Wait(ctx); err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, method, url, nil)
		if err != nil {
			return nil, err
		}

		if c.apiKey != "" {
			req.Header.Set("Authorization", "Client-ID "+c.apiKey)
		}

		resp, err := c.httpClient.Do(req)
		if err == nil && resp.StatusCode < 400 {
			return resp, nil
		}

		// Non-retriable 4xx (except 429) should fail fast.
		if err == nil && resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
			resp.Body.Close()
			return nil, fmt.Errorf("request failed: status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
		}

		if err == nil {
			resp.Body.Close()
			lastErr = fmt.Errorf("request failed with status %d", resp.StatusCode)
		} else {
			lastErr = err
		}

		if attempt == c.maxRetries {
			break
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		c.sleep(backoff)
		backoff *= 2
	}

	if lastErr == nil {
		lastErr = fmt.Errorf("request failed after retries")
	}

	return nil, lastErr
}

func urlQueryEscape(s string) string {
	replacer := strings.NewReplacer(" ", "+")
	return replacer.Replace(s)
}
