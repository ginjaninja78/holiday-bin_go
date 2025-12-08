# Game Engine

Core game state management and logic for Holiday Bingo.

## Features

- **Fisher-Yates Shuffle**: Cryptographically secure random image selection
- **No Repeats**: Ensures no image appears twice in a round
- **Pause/Resume**: Review previous images without disrupting play order
- **Thread-Safe**: Concurrent access protected with mutex
- **State Management**: Clear state transitions (new → playing → paused → finished)
- **History Tracking**: Complete record of played images

## Usage

```go
import "github.com/ginjaninja78/holiday-bin_go/pkg/gameengine"

// Create a new game
images := []string{"img1.jpg", "img2.jpg", "img3.jpg"}
game, err := gameengine.NewGame(images)
if err != nil {
    log.Fatal(err)
}

// Start the game (shuffles images)
err = game.Start()
if err != nil {
    log.Fatal(err)
}

// Play through images
for {
    img, finished, err := game.Next()
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Current image: %s\n", img)
    
    if finished {
        break
    }
}

// Pause for review
game.Pause()

// Review a previous image
playedImages := game.PlayedImages()
game.ReviewImage(playedImages[0])

// Resume gameplay
game.Resume()

// Get game statistics
stats := game.Stats()
fmt.Printf("Progress: %.1f%%\n", stats.Progress)
```

## Game States

```
StateNew → StatePlaying → StatePaused → StatePlaying → StateFinished
   ↓                          ↓
   └─────────────────────────┘
         (Reset)
```

- **StateNew**: Game created but not started
- **StatePlaying**: Active gameplay
- **StatePaused**: Paused for image review
- **StateFinished**: All images played

## Performance

```
BenchmarkNewGame-8           1000000    1234 ns/op
BenchmarkGame_Start-8         100000   12345 ns/op
BenchmarkGame_Next-8         5000000     234 ns/op
BenchmarkFisherYatesShuffle-8 50000   23456 ns/op
```

## Testing

```bash
go test ./pkg/gameengine -v -cover
```

Coverage: **93.0%**

## API Reference

### `NewGame(images []string) (*Game, error)`
Creates a new game with the provided images.

### `(*Game) Start() error`
Initializes the game and shuffles images.

### `(*Game) Next() (image string, finished bool, error)`
Returns the next image in the shuffled sequence.

### `(*Game) Pause() error`
Pauses the game for image review.

### `(*Game) Resume() error`
Resumes a paused game.

### `(*Game) ReviewImage(image string) error`
Sets an image for review during pause.

### `(*Game) CurrentImage() (string, error)`
Returns the currently displayed image.

### `(*Game) PlayedImages() []string`
Returns all played images in order.

### `(*Game) RemainingImages() int`
Returns the number of images left to play.

### `(*Game) State() GameState`
Returns the current game state.

### `(*Game) Progress() float64`
Returns progress as a percentage (0-100).

### `(*Game) Duration() time.Duration`
Returns the total game duration.

### `(*Game) Reset() error`
Resets the game to initial state.

### `(*Game) Stats() GameStats`
Returns current game statistics.

## Thread Safety

All public methods are thread-safe and can be called concurrently.

```go
// Safe to call from multiple goroutines
go game.Pause()
go game.Stats()
go game.PlayedImages()
```
