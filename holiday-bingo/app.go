package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ginjaninja78/holiday-bin_go/pkg/gallery"
	"github.com/ginjaninja78/holiday-bin_go/pkg/pdfgen"
	"github.com/ginjaninja78/holiday-bin_go/pkg/security"
	"github.com/ginjaninja78/holiday-bin_go/pkg/unsplash"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct holds the application state and provides methods for the frontend.
// This struct is bound to the Wails runtime, making all exported methods
// available to the React frontend via TypeScript bindings.
//
// Game State Management:
//   - currentImage: The image currently being displayed to players
//   - playedImages: Sequential history of all images shown in this game
//   - remainingImages: Queue of images not yet shown
//   - isPaused: Whether the game is currently paused
//   - isRunning: Whether a game session is active
//
// Thread Safety: This implementation is NOT thread-safe. For production use,
// add sync.RWMutex for concurrent access protection.
type App struct {
	ctx             context.Context // Wails runtime context for events and window control
	currentImage    string          // URL or path to current image
	playedImages    []string        // History of displayed images (ordered)
	remainingImages []string        // Queue of images yet to be shown
	isPaused        bool            // Game pause state
	isRunning       bool            // Active game session flag
	
	// Backend modules
	gallery  *gallery.Gallery
	unsplash *unsplash.Client
	pdfgen   *pdfgen.Generator
	
	// Rate limiting for Unsplash API
	requestsThisHour int
	hourStartTime    time.Time
}

// NewApp creates a new App application struct with initialized state.
// Called automatically by Wails during application startup.
//
// Returns:
//   - *App: Pointer to newly created App instance with empty slices and false flags
func NewApp() *App {
	// Ensure data directory exists
	dataDir := "data"
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		fmt.Printf("Warning: Failed to create data directory: %v\n", err)
	}
	
	// Initialize gallery
	dbPath := filepath.Join(dataDir, "gallery.db")
	gal, err := gallery.NewGallery(dbPath)
	if err != nil {
		fmt.Printf("Warning: Gallery init failed: %v\n", err)
	}
	
	// Initialize Unsplash client (key will be loaded from settings)
	unsplashClient := unsplash.NewClient("")
	
	// Initialize PDF generator
	pdfGenerator := pdfgen.NewGenerator(4)
	
	return &App{
		playedImages:    make([]string, 0, 200),
		remainingImages: make([]string, 0, 200),
		isPaused:        false,
		isRunning:       false,
		gallery:         gal,
		unsplash:        unsplashClient,
		pdfgen:          pdfGenerator,
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods for events and window control.
//
// This is a Wails lifecycle hook that runs after the window is created
// but before it's shown to the user. Use this for initialization that
// requires the window context (e.g., loading saved settings, checking
// for updates, etc.).
//
// Parameters:
//   - ctx: Wails runtime context with access to events, logging, window control
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.hourStartTime = time.Now()
	a.requestsThisHour = 0
	
	// Auto-fetch initial images if gallery is empty and we have API key
	if a.gallery != nil && a.unsplash != nil {
		count := a.gallery.Count()
		fmt.Printf("📊 Gallery has %d images\n", count)
		if count < 25 {
			fmt.Println("🔄 Gallery needs images, auto-fetching...")
			go a.autoFetchImages(25) // Fetch 25 images in background
		}
	}
}

// GameState represents the current state of the game session.
// This struct is serialized to JSON and sent to the frontend,
// enabling the React components to render the current game state.
//
// Design Pattern: This is a Data Transfer Object (DTO) that provides
// a snapshot of the game state at a point in time. It's immutable from
// the frontend's perspective.
//
// Usage Example (Frontend):
//
//	const state = await GetGameState();
//	console.log(`${state.playedImages.length} of ${state.playedImages.length + state.remainingCount} shown`);
type GameState struct {
	CurrentImage   string   `json:"currentImage"`   // URL/path of image currently displayed
	PlayedImages   []string `json:"playedImages"`   // Full history of shown images (ordered)
	RemainingCount int      `json:"remainingCount"` // Number of images not yet shown
	IsPaused       bool     `json:"isPaused"`       // Whether game is paused
	IsRunning      bool     `json:"isRunning"`      // Whether game session is active
}

// StartGame initializes a new game session with the provided image list.
// This resets all game state and prepares for a fresh game.
//
// The images are copied (not referenced) to prevent external modifications
// during gameplay. The order of images in the input slice determines the
// order they'll be shown (no shuffling is performed here).
//
// Parameters:
//   - images: Slice of image URLs or file paths to use in the game
//
// Returns:
//   - error: Non-nil if images slice is empty
//
// State Changes:
//   - remainingImages: Set to copy of input images
//   - playedImages: Reset to empty slice
//   - currentImage: Reset to empty string
//   - isPaused: Set to false
//   - isRunning: Set to true
//
// Frontend Usage:
//
//	await StartGame([
//	  "https://example.com/image1.jpg",
//	  "https://example.com/image2.jpg"
//	]);
//
// TODO: Add Fisher-Yates shuffle option for random order
// TODO: Add validation for image URL/path format
func (a *App) StartGame(images []string) error {
	if len(images) == 0 {
		return fmt.Errorf("cannot start game with empty image list")
	}

	// Deep copy to prevent external modifications
	a.remainingImages = make([]string, len(images))
	copy(a.remainingImages, images)
	
	// Reset game state
	a.playedImages = make([]string, 0, len(images))
	a.currentImage = ""
	a.isPaused = false
	a.isRunning = true

	return nil
}

// NextImage advances to the next image in the game sequence.
// This is the primary game flow method, called when the host wants to
// show a new image to players.
//
// Behavior:
//  1. Validates game is running and not paused
//  2. Moves current image to played history
//  3. Pops next image from remaining queue
//  4. Returns updated game state
//
// End of Game: When no images remain, sets isRunning to false but
// returns success (not an error). Frontend should check isRunning flag.
//
// Returns:
//   - GameState: Current game state after advancing to next image
//   - error: Non-nil if game is not running or is paused
//
// Frontend Usage:
//
//	const state = await NextImage();
//	if (!state.isRunning) {
//	  alert("Game complete! All images shown.");
//	}
//
// Thread Safety: NOT thread-safe. Don't call from multiple goroutines.
func (a *App) NextImage() (GameState, error) {
	// Validate game state
	if !a.isRunning {
		return GameState{}, fmt.Errorf("game is not running - call StartGame first")
	}

	if a.isPaused {
		return GameState{}, fmt.Errorf("game is paused - call ResumeGame first")
	}

	// Check if game is complete
	if len(a.remainingImages) == 0 {
		a.isRunning = false
		return a.GetGameState(), nil
	}

	// Move current image to history (if exists)
	if a.currentImage != "" {
		a.playedImages = append(a.playedImages, a.currentImage)
	}

	// Pop next image from queue (FIFO order)
	a.currentImage = a.remainingImages[0]
	a.remainingImages = a.remainingImages[1:]

	return a.GetGameState(), nil
}

// PauseGame pauses the current game session.
// While paused, NextImage() will return an error. The current image
// remains displayed and game state is preserved.
//
// Use Cases:
//   - Host needs a break
//   - Technical difficulties
//   - Discussion of current image
//   - Waiting for late players
//
// Returns:
//   - error: Non-nil if no game is running
//
// Frontend Usage:
//
//	await PauseGame();
//	// Show "PAUSED" overlay to players
func (a *App) PauseGame() error {
	if !a.isRunning {
		return fmt.Errorf("no game is running")
	}
	a.isPaused = true
	return nil
}

// ResumeGame resumes a paused game session.
// After resuming, NextImage() can be called again to continue the game.
//
// Returns:
//   - error: Non-nil if no game is running or game is not paused
//
// Frontend Usage:
//
//	await ResumeGame();
//	// Hide "PAUSED" overlay
//	// Enable "Next Image" button
func (a *App) ResumeGame() error {
	if !a.isRunning {
		return fmt.Errorf("no game is running")
	}
	if !a.isPaused {
		return fmt.Errorf("game is not paused")
	}
	a.isPaused = false
	return nil
}

// GetGameState returns a snapshot of the current game state.
// This is a read-only operation that doesn't modify any state.
//
// Returns:
//   - GameState: Complete state snapshot including current image,
//     played history, remaining count, and status flags
//
// Frontend Usage:
//
//	const state = await GetGameState();
//	console.log(`Progress: ${state.playedImages.length} / ${state.playedImages.length + state.remainingCount}`);
//
// Performance: O(1) - no copying of slices, just references
func (a *App) GetGameState() GameState {
	return GameState{
		CurrentImage:   a.currentImage,
		PlayedImages:   a.playedImages,
		RemainingCount: len(a.remainingImages),
		IsPaused:       a.isPaused,
		IsRunning:      a.isRunning,
	}
}

// GeneratePDFs generates printable bingo card PDFs for distribution to players.
// This is a MOCK implementation for frontend testing. Production version should
// integrate with pkg/pdfgen for actual PDF generation.
//
// Event-Driven Progress:
// Emits "pdf:progress" events during generation for real-time UI updates.
// Frontend can listen to these events to show a progress bar.
//
// Parameters:
//   - games: Number of different bingo games (1-20 recommended)
//   - players: Number of players per game (1-500 recommended)
//
// Returns:
//   - error: Non-nil if input validation fails
//
// Events Emitted:
//   - "pdf:progress" with {current: int, total: int} during generation
//   - "pdf:complete" with {count: int} when finished
//
// Frontend Usage:
//
//	// Listen for progress
//	EventsOn('pdf:progress', (data) => {
//	  setProgress(data.current / data.total * 100);
//	});
//
//	// Start generation
//	await GeneratePDFs(5, 20); // 5 games × 20 players = 100 cards
//
// TODO: Replace with pkg/pdfgen integration
// TODO: Add file path selection dialog
// TODO: Add PDF compression options
// TODO: Add custom pattern support
func (a *App) GeneratePDFs(games int, players int) error {
	if games < 1 || players < 1 {
		return fmt.Errorf("games and players must be positive integers (got games=%d, players=%d)", games, players)
	}

	// POC: Use dummy images
	imageURLs := []string{
		"https://images.unsplash.com/photo-1512389142860-9c449e58a543?w=400",
		"https://images.unsplash.com/photo-1543589077-47d81606c1bf?w=400",
		"https://images.unsplash.com/photo-1544551763-46a013bb70d5?w=400",
	}
	
	// Replicate to get 30 images for testing
	for len(imageURLs) < 30 {
		imageURLs = append(imageURLs, imageURLs[:3]...)
	}
	imageURLs = imageURLs[:30]
	
	total := games * players
	
	progress := func(done, total int) {
		runtime.EventsEmit(a.ctx, "pdf:progress", map[string]interface{}{
			"current": done,
			"total":   total,
		})
	}
	
	_, genErr := a.pdfgen.GenerateBatch(imageURLs, games, players, progress)
	if genErr != nil {
		return fmt.Errorf("PDF generation failed: %w", genErr)
	}
	
	runtime.EventsEmit(a.ctx, "pdf:complete", map[string]interface{}{
		"count": total,
	})
	
	return nil
}

// SaveSettings persists application settings to disk.
// This is a STUB implementation for frontend testing. Production version
// should write to a JSON file or SQLite database.
//
// Parameters:
//   - unsplashKey: Unsplash API access key for image fetching
//   - searchTags: Comma-separated tags for image search (e.g., "winter,holiday,festive")
//
// Returns:
//   - error: Non-nil if file write fails (not implemented yet)
//
// Frontend Usage:
//
//	await SaveSettings(apiKey, "winter,holiday,christmas");
//
// TODO: Implement JSON file persistence to %APPDATA%/HolidayBingo/settings.json
// TODO: Add encryption for API keys using Windows Data Protection API (DPAPI)
// TODO: Add settings validation (URL format, key length, etc.)
func (a *App) SaveSettings(unsplashKey string, searchTags string) error {
	encryptedKey, err := security.Encrypt(unsplashKey)
	if err != nil {
		return fmt.Errorf("failed to encrypt API key: %w", err)
	}
	
	settingsDir := filepath.Join(os.Getenv("APPDATA"), "HolidayBingo")
	if err := os.MkdirAll(settingsDir, 0700); err != nil {
		return err
	}
	
	settings := map[string]string{
		"unsplashKey": encryptedKey,
		"searchTags":  searchTags,
	}
	
	data, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	
	settingsFile := filepath.Join(settingsDir, "settings.json")
	return os.WriteFile(settingsFile, data, 0600)
}

// LoadSettings retrieves application settings from disk.
// This is a STUB implementation that returns default values.
// Production version should read from the same location as SaveSettings.
//
// Returns:
//   - map[string]string: Settings key-value pairs
//   - error: Non-nil if file read fails (not implemented yet)
//
// Frontend Usage:
//
//	const settings = await LoadSettings();
//	setApiKey(settings.unsplashKey);
//	setTags(settings.searchTags);
//
// Default Values:
//   - unsplashKey: "" (empty - user must configure)
//   - searchTags: "winter, holiday, festive"
//
// TODO: Implement JSON file reading from %APPDATA%/HolidayBingo/settings.json
// TODO: Add settings migration for version updates
// TODO: Add settings validation and sanitization
func (a *App) LoadSettings() (map[string]string, error) {
	settingsFile := filepath.Join(os.Getenv("APPDATA"), "HolidayBingo", "settings.json")
	
	data, err := os.ReadFile(settingsFile)
	if err != nil {
		return map[string]string{
			"unsplashKey": "",
			"searchTags":  "winter, holiday, festive",
		}, nil
	}
	
	var settings map[string]string
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, err
	}
	
	if encryptedKey, ok := settings["unsplashKey"]; ok && encryptedKey != "" {
		decryptedKey, err := security.Decrypt(encryptedKey)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt API key: %w", err)
		}
		settings["unsplashKey"] = decryptedKey
		a.unsplash = unsplash.NewClient(decryptedKey)
	}
	
	return settings, nil
}

// GetImagePath resolves a filename to an absolute file system path.
// This helper function is used by the frontend to get full paths for
// image display and loading.
//
// Parameters:
//   - filename: Image filename (e.g., "winter-scene-01.jpg")
//
// Returns:
//   - string: Absolute path to image file
//   - error: Non-nil if path resolution fails
//
// Path Structure:
//
//	<current-dir>/data/images/<filename>
//
// Frontend Usage:
//
//	const fullPath = await GetImagePath("winter-01.jpg");
//	// fullPath: "C:\Users\...\holiday-bin_go\data\images\winter-01.jpg"
//
// TODO: Add path traversal validation to prevent directory escape attacks
// TODO: Add file existence check
// TODO: Support for multiple image directories
func (a *App) GetImagePath(filename string) (string, error) {
	// Construct path: ./data/images/<filename>
	absPath, err := filepath.Abs(filepath.Join("data", "images", filename))
	if err != nil {
		return "", fmt.Errorf("failed to resolve image path for %s: %w", filename, err)
	}
	return absPath, nil
}

// GetGalleryInfo returns information about the gallery state
func (a *App) GetGalleryInfo() map[string]interface{} {
	if a.gallery == nil {
		return map[string]interface{}{
			"total":  0,
			"status": "not initialized",
		}
	}
	
	// Check rate limit status
	if time.Since(a.hourStartTime) > time.Hour {
		a.requestsThisHour = 0
		a.hourStartTime = time.Now()
	}
	
	remaining := 50 - a.requestsThisHour
	minutesUntilReset := 60 - int(time.Since(a.hourStartTime).Minutes())
	
	return map[string]interface{}{
		"total":              a.gallery.Count(),
		"status":             "ready",
		"requestsThisHour":   a.requestsThisHour,
		"requestsRemaining":  remaining,
		"minutesUntilReset":  minutesUntilReset,
		"hasApiKey":          a.unsplash != nil && a.unsplash.HasKey(),
	}
}

// GetGalleryImages returns a list of image URLs from the gallery for game use
func (a *App) GetGalleryImages(count int) ([]string, error) {
	if a.gallery == nil {
		return nil, fmt.Errorf("gallery not initialized")
	}
	
	images, err := a.gallery.GetRandomImages(count)
	if err != nil {
		return nil, fmt.Errorf("failed to get gallery images: %w", err)
	}
	
	urls := make([]string, len(images))
	for i, img := range images {
		urls[i] = img.URL
	}
	
	return urls, nil
}

// FetchWinterImages fetches winter holiday images from Unsplash
func (a *App) FetchWinterImages(count int) string {
	if a.unsplash == nil || !a.unsplash.HasKey() {
		return "❌ No Unsplash API key configured. Please add key in Settings."
	}
	
	if a.gallery == nil {
		return "❌ Gallery not initialized"
	}
	
	// Check rate limit
	if time.Since(a.hourStartTime) > time.Hour {
		a.requestsThisHour = 0
		a.hourStartTime = time.Now()
	}
	
	available := 50 - a.requestsThisHour
	if available <= 0 {
		minutesLeft := 60 - int(time.Since(a.hourStartTime).Minutes())
		return fmt.Sprintf("⚠️ Rate limit reached (50/hour). Resets in %d minutes.", minutesLeft)
	}
	
	// Limit to what's available
	if count > available {
		count = available
	}
	
	// Fetch from multiple winter holiday queries
	queries := []string{
		"winter snow festive",
		"holiday celebration",
		"christmas lights",
		"winter wonderland",
	}
	
	totalFetched := 0
	perQuery := count / len(queries)
	if perQuery < 1 {
		perQuery = 1
	}
	
	for _, query := range queries {
		if totalFetched >= count {
			break
		}
		
		toFetch := perQuery
		if totalFetched+toFetch > count {
			toFetch = count - totalFetched
		}

		fmt.Printf("🔍 Searching Unsplash: '%s' (fetching %d)...\n", query, toFetch)
		
		photos, err := a.unsplash.SearchPhotos(a.ctx, query, toFetch)
		if err != nil {
			fmt.Printf("⚠️  Search failed for '%s': %v\n", query, err)
			continue
		}
		
		a.requestsThisHour++
		
		// Add images to gallery
		for _, photo := range photos {
			img := gallery.Image{
				Filename: fmt.Sprintf("%s.jpg", photo.ID),
				URL:      photo.URLs.Full,
				Source:   "unsplash",
				Tags:     []string{query, "winter", "holiday"},
			}
			
			id, err := a.gallery.AddImage(img)
			if err != nil {
				fmt.Printf("⚠️  Failed to add image %s: %v\n", photo.ID, err)
				continue
			}
			
			fmt.Printf("✅ Added image %d: %s\n", id, photo.ID)
			totalFetched++
			
			// TODO: Trigger download tracking (required by Unsplash)
			// go a.unsplash.TriggerDownload(a.ctx, photo.ID)
		}
	}
	
	currentTotal := a.gallery.Count()
	requestsRemaining := 50 - a.requestsThisHour
	
	return fmt.Sprintf("✅ Fetched %d new images! Gallery now has %d total. %d API requests remaining this hour.", 
		totalFetched, currentTotal, requestsRemaining)
}

// autoFetchImages fetches images in background at startup
func (a *App) autoFetchImages(target int) {
	time.Sleep(2 * time.Second) // Let app finish loading
	
	current := a.gallery.Count()
	needed := target - current
	
	if needed <= 0 {
		return
	}
	
	fmt.Printf("🔄 Auto-fetching %d images to reach target of %d...\n", needed, target)
	result := a.FetchWinterImages(needed)
	fmt.Println(result)
}
