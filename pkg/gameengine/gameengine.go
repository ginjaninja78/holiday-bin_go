// Package gameengine provides core game state management and logic for Holiday Bingo.
//
// The game engine handles:
// - Random image selection using Fisher-Yates shuffle
// - No-repeat-per-round logic
// - Game state management (playing, paused, finished)
// - History tracking for played images
// - Pause/resume functionality
package gameengine

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"sync"
	"time"
)

// GameState represents the current state of the game
type GameState int

const (
	// StateNew indicates a newly created game that hasn't started
	StateNew GameState = iota
	// StatePlaying indicates the game is actively running
	StatePlaying
	// StatePaused indicates the game is paused (for image review)
	StatePaused
	// StateFinished indicates all images have been played
	StateFinished
)

// String returns the string representation of the game state
func (s GameState) String() string {
	switch s {
	case StateNew:
		return "new"
	case StatePlaying:
		return "playing"
	case StatePaused:
		return "paused"
	case StateFinished:
		return "finished"
	default:
		return "unknown"
	}
}

// Game represents a single bingo game session
type Game struct {
	mu sync.RWMutex
	
	// Game configuration
	images []string // All available images for this game
	
	// Game state
	state GameState
	shuffledImages []string // Randomized order of images
	currentIndex int // Current position in shuffled images
	playedImages []string // History of played images in order
	
	// Pause/resume state
	pausedAtIndex int // Index when game was paused
	reviewImage string // Image being reviewed during pause
	
	// Timestamps
	startedAt time.Time
	pausedAt time.Time
	finishedAt time.Time
}

// NewGame creates a new game with the provided images
//
// Parameters:
//   - images: Slice of image paths/URLs to use in the game
//
// Returns a new Game instance or an error if images slice is empty
func NewGame(images []string) (*Game, error) {
	if len(images) == 0 {
		return nil, fmt.Errorf("cannot create game with zero images")
	}
	
	// Create a copy to avoid external modifications
	imagesCopy := make([]string, len(images))
	copy(imagesCopy, images)
	
	game := &Game{
		images: imagesCopy,
		state: StateNew,
		currentIndex: -1,
		pausedAtIndex: -1,
	}
	
	return game, nil
}

// Start initializes the game and shuffles the images
//
// This must be called before calling Next(). Calling Start() on an already
// started game will return an error.
func (g *Game) Start() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	
	if g.state != StateNew {
		return fmt.Errorf("game already started (current state: %s)", g.state)
	}
	
	// Shuffle images using Fisher-Yates algorithm
	shuffled, err := fisherYatesShuffle(g.images)
	if err != nil {
		return fmt.Errorf("failed to shuffle images: %w", err)
	}
	
	g.shuffledImages = shuffled
	g.currentIndex = -1
	g.playedImages = make([]string, 0, len(g.images))
	g.state = StatePlaying
	g.startedAt = time.Now()
	
	return nil
}

// Next returns the next image in the shuffled sequence
//
// Returns:
//   - image: The next image path/URL
//   - finished: true if this was the last image
//   - error: if game is not in playing state
func (g *Game) Next() (image string, finished bool, err error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	
	if g.state != StatePlaying {
		return "", false, fmt.Errorf("game not in playing state (current: %s)", g.state)
	}
	
	g.currentIndex++
	
	if g.currentIndex >= len(g.shuffledImages) {
		g.state = StateFinished
		g.finishedAt = time.Now()
		return "", true, nil
	}
	
	image = g.shuffledImages[g.currentIndex]
	g.playedImages = append(g.playedImages, image)
	
	finished = g.currentIndex == len(g.shuffledImages)-1
	if finished {
		g.state = StateFinished
		g.finishedAt = time.Now()
	}
	
	return image, finished, nil
}

// Pause pauses the game for image review
//
// When paused, the game state is preserved and can be resumed later.
// Returns an error if the game is not in playing state.
func (g *Game) Pause() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	
	if g.state != StatePlaying {
		return fmt.Errorf("cannot pause game in state: %s", g.state)
	}
	
	g.state = StatePaused
	g.pausedAtIndex = g.currentIndex
	g.pausedAt = time.Now()
	
	return nil
}

// Resume resumes a paused game
//
// Returns an error if the game is not in paused state.
func (g *Game) Resume() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	
	if g.state != StatePaused {
		return fmt.Errorf("cannot resume game in state: %s", g.state)
	}
	
	g.state = StatePlaying
	g.reviewImage = ""
	
	return nil
}

// ReviewImage sets an image for review during pause
//
// This allows viewing a previously played image without disrupting
// the play order. Returns an error if the game is not paused.
func (g *Game) ReviewImage(image string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	
	if g.state != StatePaused {
		return fmt.Errorf("can only review images when paused (current: %s)", g.state)
	}
	
	// Verify image exists in played images
	found := false
	for _, played := range g.playedImages {
		if played == image {
			found = true
			break
		}
	}
	
	if !found {
		return fmt.Errorf("image not found in played images: %s", image)
	}
	
	g.reviewImage = image
	return nil
}

// CurrentImage returns the currently displayed image
//
// During normal play, this is the last image from Next().
// During pause with review, this is the review image.
func (g *Game) CurrentImage() (string, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	
	if g.state == StatePaused && g.reviewImage != "" {
		return g.reviewImage, nil
	}
	
	if g.currentIndex < 0 || g.currentIndex >= len(g.shuffledImages) {
		return "", fmt.Errorf("no current image")
	}
	
	return g.shuffledImages[g.currentIndex], nil
}

// PlayedImages returns a copy of all played images in order
func (g *Game) PlayedImages() []string {
	g.mu.RLock()
	defer g.mu.RUnlock()
	
	played := make([]string, len(g.playedImages))
	copy(played, g.playedImages)
	return played
}

// RemainingImages returns the number of images left to play
func (g *Game) RemainingImages() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	
	if g.state == StateNew {
		return len(g.images)
	}
	
	return len(g.shuffledImages) - g.currentIndex - 1
}

// State returns the current game state
func (g *Game) State() GameState {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.state
}

// Progress returns the current progress as a percentage (0-100)
func (g *Game) Progress() float64 {
	g.mu.RLock()
	defer g.mu.RUnlock()
	
	if g.state == StateNew || len(g.shuffledImages) == 0 {
		return 0.0
	}
	
	return float64(g.currentIndex+1) / float64(len(g.shuffledImages)) * 100.0
}

// Duration returns the total game duration
//
// For active games, returns time since start.
// For finished games, returns total duration.
// For paused games, returns time up to pause.
func (g *Game) Duration() time.Duration {
	g.mu.RLock()
	defer g.mu.RUnlock()
	
	switch g.state {
	case StateNew:
		return 0
	case StatePlaying:
		return time.Since(g.startedAt)
	case StatePaused:
		return g.pausedAt.Sub(g.startedAt)
	case StateFinished:
		return g.finishedAt.Sub(g.startedAt)
	default:
		return 0
	}
}

// Reset resets the game to initial state
//
// This allows replaying the same game with a new shuffle.
func (g *Game) Reset() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	
	g.state = StateNew
	g.shuffledImages = nil
	g.currentIndex = -1
	g.playedImages = nil
	g.pausedAtIndex = -1
	g.reviewImage = ""
	g.startedAt = time.Time{}
	g.pausedAt = time.Time{}
	g.finishedAt = time.Time{}
	
	return nil
}

// fisherYatesShuffle performs a Fisher-Yates shuffle on a string slice
//
// This algorithm provides a uniform random permutation with O(n) complexity.
// Uses crypto/rand for cryptographically secure randomness.
func fisherYatesShuffle(items []string) ([]string, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("cannot shuffle empty slice")
	}
	
	// Create a copy to avoid modifying the original
	result := make([]string, len(items))
	copy(result, items)
	
	// Fisher-Yates shuffle
	for i := len(result) - 1; i > 0; i-- {
		// Generate random index from 0 to i (inclusive)
		jBig, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return nil, fmt.Errorf("crypto/rand failed: %w", err)
		}
		j := int(jBig.Int64())
		
		// Swap
		result[i], result[j] = result[j], result[i]
	}
	
	return result, nil
}

// GameStats holds statistics about a game
type GameStats struct {
	TotalImages int
	PlayedImages int
	RemainingImages int
	Progress float64
	Duration time.Duration
	State string
}

// Stats returns current game statistics
func (g *Game) Stats() GameStats {
	g.mu.RLock()
	defer g.mu.RUnlock()
	
	return GameStats{
		TotalImages: len(g.images),
		PlayedImages: len(g.playedImages),
		RemainingImages: g.RemainingImages(),
		Progress: g.Progress(),
		Duration: g.Duration(),
		State: g.state.String(),
	}
}
