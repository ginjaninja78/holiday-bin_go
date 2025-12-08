package gameengine

import (
	"testing"
	"time"
)

func TestNewGame(t *testing.T) {
	tests := []struct {
		name    string
		images  []string
		wantErr bool
	}{
		{
			name:    "valid game with images",
			images:  []string{"img1.jpg", "img2.jpg", "img3.jpg"},
			wantErr: false,
		},
		{
			name:    "empty images slice",
			images:  []string{},
			wantErr: true,
		},
		{
			name:    "nil images slice",
			images:  nil,
			wantErr: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewGame(tt.images)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewGame() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got == nil {
				t.Error("NewGame() returned nil game")
			}
			if !tt.wantErr && got.State() != StateNew {
				t.Errorf("NewGame() state = %v, want %v", got.State(), StateNew)
			}
		})
	}
}

func TestGame_Start(t *testing.T) {
	images := []string{"img1.jpg", "img2.jpg", "img3.jpg"}
	
	t.Run("start new game", func(t *testing.T) {
		game, err := NewGame(images)
		if err != nil {
			t.Fatalf("NewGame() failed: %v", err)
		}
		
		err = game.Start()
		if err != nil {
			t.Errorf("Start() error = %v", err)
		}
		
		if game.State() != StatePlaying {
			t.Errorf("State() = %v, want %v", game.State(), StatePlaying)
		}
	})
	
	t.Run("cannot start already started game", func(t *testing.T) {
		game, _ := NewGame(images)
		game.Start()
		
		err := game.Start()
		if err == nil {
			t.Error("Start() should return error for already started game")
		}
	})
}

func TestGame_Next(t *testing.T) {
	images := []string{"img1.jpg", "img2.jpg", "img3.jpg"}
	
	t.Run("iterate through all images", func(t *testing.T) {
		game, _ := NewGame(images)
		game.Start()
		
		seen := make(map[string]bool)
		
		for i := 0; i < len(images); i++ {
			img, finished, err := game.Next()
			if err != nil {
				t.Fatalf("Next() error = %v", err)
			}
			
			if img == "" {
				t.Error("Next() returned empty image")
			}
			
			seen[img] = true
			
			if i == len(images)-1 && !finished {
				t.Error("Next() should return finished=true on last image")
			}
			if i < len(images)-1 && finished {
				t.Error("Next() should return finished=false before last image")
			}
		}
		
		// Verify all images were seen
		if len(seen) != len(images) {
			t.Errorf("Saw %d unique images, want %d", len(seen), len(images))
		}
		
		// Verify state is finished
		if game.State() != StateFinished {
			t.Errorf("State() = %v, want %v", game.State(), StateFinished)
		}
	})
	
	t.Run("cannot call next on unstarted game", func(t *testing.T) {
		game, _ := NewGame(images)
		
		_, _, err := game.Next()
		if err == nil {
			t.Error("Next() should return error for unstarted game")
		}
	})
	
	t.Run("cannot call next on finished game", func(t *testing.T) {
		game, _ := NewGame(images)
		game.Start()
		
		// Play all images
		for i := 0; i < len(images); i++ {
			game.Next()
		}
		
		_, _, err := game.Next()
		if err == nil {
			t.Error("Next() should return error for finished game")
		}
	})
}

func TestGame_Pause_Resume(t *testing.T) {
	images := []string{"img1.jpg", "img2.jpg", "img3.jpg"}
	
	t.Run("pause and resume game", func(t *testing.T) {
		game, _ := NewGame(images)
		game.Start()
		game.Next()
		
		err := game.Pause()
		if err != nil {
			t.Errorf("Pause() error = %v", err)
		}
		
		if game.State() != StatePaused {
			t.Errorf("State() = %v, want %v", game.State(), StatePaused)
		}
		
		err = game.Resume()
		if err != nil {
			t.Errorf("Resume() error = %v", err)
		}
		
		if game.State() != StatePlaying {
			t.Errorf("State() = %v, want %v", game.State(), StatePlaying)
		}
	})
	
	t.Run("cannot pause unstarted game", func(t *testing.T) {
		game, _ := NewGame(images)
		
		err := game.Pause()
		if err == nil {
			t.Error("Pause() should return error for unstarted game")
		}
	})
	
	t.Run("cannot resume unpaused game", func(t *testing.T) {
		game, _ := NewGame(images)
		game.Start()
		
		err := game.Resume()
		if err == nil {
			t.Error("Resume() should return error for unpaused game")
		}
	})
}

func TestGame_ReviewImage(t *testing.T) {
	images := []string{"img1.jpg", "img2.jpg", "img3.jpg"}
	
	t.Run("review played image", func(t *testing.T) {
		game, _ := NewGame(images)
		game.Start()
		
		img1, _, _ := game.Next()
		img2, _, _ := game.Next()
		
		game.Pause()
		
		err := game.ReviewImage(img1)
		if err != nil {
			t.Errorf("ReviewImage() error = %v", err)
		}
		
		current, _ := game.CurrentImage()
		if current != img1 {
			t.Errorf("CurrentImage() = %v, want %v", current, img1)
		}
		
		game.Resume()
		
		current, _ = game.CurrentImage()
		if current != img2 {
			t.Errorf("After resume, CurrentImage() = %v, want %v", current, img2)
		}
	})
	
	t.Run("cannot review unplayed image", func(t *testing.T) {
		game, _ := NewGame(images)
		game.Start()
		game.Next()
		game.Pause()
		
		err := game.ReviewImage("unplayed.jpg")
		if err == nil {
			t.Error("ReviewImage() should return error for unplayed image")
		}
	})
	
	t.Run("cannot review when not paused", func(t *testing.T) {
		game, _ := NewGame(images)
		game.Start()
		img, _, _ := game.Next()
		
		err := game.ReviewImage(img)
		if err == nil {
			t.Error("ReviewImage() should return error when not paused")
		}
	})
}

func TestGame_PlayedImages(t *testing.T) {
	images := []string{"img1.jpg", "img2.jpg", "img3.jpg"}
	
	game, _ := NewGame(images)
	game.Start()
	
	if len(game.PlayedImages()) != 0 {
		t.Error("PlayedImages() should be empty before any images played")
	}
	
	game.Next()
	if len(game.PlayedImages()) != 1 {
		t.Errorf("PlayedImages() length = %d, want 1", len(game.PlayedImages()))
	}
	
	game.Next()
	if len(game.PlayedImages()) != 2 {
		t.Errorf("PlayedImages() length = %d, want 2", len(game.PlayedImages()))
	}
}

func TestGame_RemainingImages(t *testing.T) {
	images := []string{"img1.jpg", "img2.jpg", "img3.jpg"}
	
	game, _ := NewGame(images)
	
	if game.RemainingImages() != 3 {
		t.Errorf("RemainingImages() = %d, want 3", game.RemainingImages())
	}
	
	game.Start()
	game.Next()
	
	if game.RemainingImages() != 2 {
		t.Errorf("RemainingImages() = %d, want 2", game.RemainingImages())
	}
}

func TestGame_Progress(t *testing.T) {
	images := []string{"img1.jpg", "img2.jpg", "img3.jpg", "img4.jpg"}
	
	game, _ := NewGame(images)
	
	if game.Progress() != 0.0 {
		t.Errorf("Progress() = %f, want 0.0", game.Progress())
	}
	
	game.Start()
	game.Next()
	
	expected := 25.0 // 1/4 = 25%
	if game.Progress() != expected {
		t.Errorf("Progress() = %f, want %f", game.Progress(), expected)
	}
	
	game.Next()
	expected = 50.0 // 2/4 = 50%
	if game.Progress() != expected {
		t.Errorf("Progress() = %f, want %f", game.Progress(), expected)
	}
}

func TestGame_Duration(t *testing.T) {
	images := []string{"img1.jpg", "img2.jpg"}
	
	game, _ := NewGame(images)
	
	if game.Duration() != 0 {
		t.Error("Duration() should be 0 for new game")
	}
	
	game.Start()
	time.Sleep(10 * time.Millisecond)
	
	duration := game.Duration()
	if duration < 10*time.Millisecond {
		t.Errorf("Duration() = %v, want >= 10ms", duration)
	}
}

func TestGame_Reset(t *testing.T) {
	images := []string{"img1.jpg", "img2.jpg", "img3.jpg"}
	
	game, _ := NewGame(images)
	game.Start()
	game.Next()
	game.Next()
	
	err := game.Reset()
	if err != nil {
		t.Errorf("Reset() error = %v", err)
	}
	
	if game.State() != StateNew {
		t.Errorf("State() = %v, want %v after reset", game.State(), StateNew)
	}
	
	if len(game.PlayedImages()) != 0 {
		t.Error("PlayedImages() should be empty after reset")
	}
	
	if game.RemainingImages() != len(images) {
		t.Errorf("RemainingImages() = %d, want %d after reset", game.RemainingImages(), len(images))
	}
}

func TestGame_Stats(t *testing.T) {
	images := []string{"img1.jpg", "img2.jpg", "img3.jpg"}
	
	game, _ := NewGame(images)
	game.Start()
	game.Next()
	
	stats := game.Stats()
	
	if stats.TotalImages != 3 {
		t.Errorf("Stats.TotalImages = %d, want 3", stats.TotalImages)
	}
	
	if stats.PlayedImages != 1 {
		t.Errorf("Stats.PlayedImages = %d, want 1", stats.PlayedImages)
	}
	
	if stats.RemainingImages != 2 {
		t.Errorf("Stats.RemainingImages = %d, want 2", stats.RemainingImages)
	}
	
	if stats.State != "playing" {
		t.Errorf("Stats.State = %s, want playing", stats.State)
	}
}

func TestFisherYatesShuffle(t *testing.T) {
	t.Run("shuffle produces different order", func(t *testing.T) {
		original := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}
		
		shuffled, err := fisherYatesShuffle(original)
		if err != nil {
			t.Fatalf("fisherYatesShuffle() error = %v", err)
		}
		
		// Verify same length
		if len(shuffled) != len(original) {
			t.Errorf("Shuffled length = %d, want %d", len(shuffled), len(original))
		}
		
		// Verify all elements present
		counts := make(map[string]int)
		for _, item := range shuffled {
			counts[item]++
		}
		
		for _, item := range original {
			if counts[item] != 1 {
				t.Errorf("Item %s appears %d times, want 1", item, counts[item])
			}
		}
	})
	
	t.Run("shuffle is random", func(t *testing.T) {
		original := []string{"a", "b", "c", "d", "e"}
		
		// Run multiple shuffles and verify they're not all the same
		firstShuffle, _ := fisherYatesShuffle(original)
		differentFound := false
		
		for i := 0; i < 10; i++ {
			shuffle, _ := fisherYatesShuffle(original)
			
			different := false
			for j := range shuffle {
				if shuffle[j] != firstShuffle[j] {
					different = true
					break
				}
			}
			
			if different {
				differentFound = true
				break
			}
		}
		
		if !differentFound {
			t.Error("All shuffles produced identical results (extremely unlikely)")
		}
	})
	
	t.Run("empty slice returns error", func(t *testing.T) {
		_, err := fisherYatesShuffle([]string{})
		if err == nil {
			t.Error("fisherYatesShuffle() should return error for empty slice")
		}
	})
}

func TestGameState_String(t *testing.T) {
	tests := []struct {
		state GameState
		want  string
	}{
		{StateNew, "new"},
		{StatePlaying, "playing"},
		{StatePaused, "paused"},
		{StateFinished, "finished"},
		{GameState(999), "unknown"},
	}
	
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.state.String(); got != tt.want {
				t.Errorf("GameState.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Benchmark tests
func BenchmarkNewGame(b *testing.B) {
	images := make([]string, 200)
	for i := range images {
		images[i] = "image.jpg"
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = NewGame(images)
	}
}

func BenchmarkGame_Start(b *testing.B) {
	images := make([]string, 200)
	for i := range images {
		images[i] = "image.jpg"
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		game, _ := NewGame(images)
		_ = game.Start()
	}
}

func BenchmarkGame_Next(b *testing.B) {
	images := make([]string, 200)
	for i := range images {
		images[i] = "image.jpg"
	}
	
	game, _ := NewGame(images)
	game.Start()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if game.State() == StateFinished {
			game.Reset()
			game.Start()
		}
		_, _, _ = game.Next()
	}
}

func BenchmarkFisherYatesShuffle(b *testing.B) {
	images := make([]string, 200)
	for i := range images {
		images[i] = "image.jpg"
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = fisherYatesShuffle(images)
	}
}
