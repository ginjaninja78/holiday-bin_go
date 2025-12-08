package cardgen

import (
	"strings"
	"sync"
	"testing"
)

func TestGenerate(t *testing.T) {
	Reset() // Start with clean state
	
	tests := []struct {
		name    string
		wantLen int
		wantErr bool
	}{
		{
			name:    "generates valid 5-character ID",
			wantLen: 5,
			wantErr: false,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Generate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Generate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if len(got) != tt.wantLen {
				t.Errorf("Generate() length = %v, want %v", len(got), tt.wantLen)
			}
			if !got.IsValid() {
				t.Errorf("Generate() produced invalid ID: %v", got)
			}
		})
	}
}

func TestCardID_IsValid(t *testing.T) {
	tests := []struct {
		name string
		id   CardID
		want bool
	}{
		{
			name: "valid 5-character ID",
			id:   "A2B3C",
			want: true,
		},
		{
			name: "too short",
			id:   "A2B3",
			want: false,
		},
		{
			name: "too long",
			id:   "A2B3C4",
			want: false,
		},
		{
			name: "contains zero (ambiguous)",
			id:   "A2B0C",
			want: false,
		},
		{
			name: "contains O (ambiguous)",
			id:   "A2BOC",
			want: false,
		},
		{
			name: "contains 1 (ambiguous)",
			id:   "A1B3C",
			want: false,
		},
		{
			name: "contains I (ambiguous)",
			id:   "AIBCD",
			want: false,
		},
		{
			name: "contains lowercase l (ambiguous)",
			id:   "AlBCD",
			want: false,
		},
		{
			name: "all valid characters",
			id:   "ABCDE",
			want: true,
		},
		{
			name: "all valid numbers",
			id:   "23456",
			want: true,
		},
		{
			name: "mixed valid chars",
			id:   "A2K9Z",
			want: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.id.IsValid(); got != tt.want {
				t.Errorf("CardID.IsValid() = %v, want %v for ID %q", got, tt.want, tt.id)
			}
		})
	}
}

func TestGenerate_Uniqueness(t *testing.T) {
	Reset()
	
	const iterations = 10000
	ids := make(map[string]bool, iterations)
	
	for i := 0; i < iterations; i++ {
		id, err := Generate()
		if err != nil {
			t.Fatalf("Generate() failed at iteration %d: %v", i, err)
		}
		
		if ids[id.String()] {
			t.Errorf("Duplicate ID generated: %v at iteration %d", id, i)
		}
		ids[id.String()] = true
	}
	
	if len(ids) != iterations {
		t.Errorf("Expected %d unique IDs, got %d", iterations, len(ids))
	}
}

func TestGenerate_NoAmbiguousCharacters(t *testing.T) {
	Reset()
	
	ambiguous := []rune{'0', 'O', '1', 'I', 'l'}
	const iterations = 1000
	
	for i := 0; i < iterations; i++ {
		id, err := Generate()
		if err != nil {
			t.Fatalf("Generate() failed: %v", err)
		}
		
		for _, char := range id.String() {
			for _, amb := range ambiguous {
				if char == amb {
					t.Errorf("Generated ID %q contains ambiguous character %q", id, amb)
				}
			}
		}
	}
}

func TestGenerateBatch(t *testing.T) {
	tests := []struct {
		name    string
		count   int
		wantErr bool
	}{
		{
			name:    "generate 10 IDs",
			count:   10,
			wantErr: false,
		},
		{
			name:    "generate 100 IDs",
			count:   100,
			wantErr: false,
		},
		{
			name:    "generate 1000 IDs",
			count:   1000,
			wantErr: false,
		},
		{
			name:    "zero count",
			count:   0,
			wantErr: true,
		},
		{
			name:    "negative count",
			count:   -1,
			wantErr: true,
		},
		{
			name:    "count too large",
			count:   2000000,
			wantErr: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			Reset()
			
			got, err := GenerateBatch(tt.count)
			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateBatch() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			
			if tt.wantErr {
				return
			}
			
			if len(got) != tt.count {
				t.Errorf("GenerateBatch() returned %d IDs, want %d", len(got), tt.count)
			}
			
			// Check uniqueness
			seen := make(map[string]bool, len(got))
			for _, id := range got {
				if seen[id.String()] {
					t.Errorf("Duplicate ID in batch: %v", id)
				}
				seen[id.String()] = true
				
				if !id.IsValid() {
					t.Errorf("Invalid ID in batch: %v", id)
				}
			}
		})
	}
}

func TestGenerateBatch_Concurrent(t *testing.T) {
	Reset()
	
	const (
		goroutines = 10
		idsPerGoroutine = 100
	)
	
	var wg sync.WaitGroup
	allIDs := make(chan CardID, goroutines*idsPerGoroutine)
	errors := make(chan error, goroutines)
	
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			
			ids, err := GenerateBatch(idsPerGoroutine)
			if err != nil {
				errors <- err
				return
			}
			
			for _, id := range ids {
				allIDs <- id
			}
		}()
	}
	
	wg.Wait()
	close(allIDs)
	close(errors)
	
	// Check for errors
	for err := range errors {
		t.Errorf("Concurrent generation error: %v", err)
	}
	
	// Check uniqueness across all goroutines
	seen := make(map[string]bool)
	count := 0
	for id := range allIDs {
		if seen[id.String()] {
			t.Errorf("Duplicate ID across goroutines: %v", id)
		}
		seen[id.String()] = true
		count++
	}
	
	expectedCount := goroutines * idsPerGoroutine
	if count != expectedCount {
		t.Errorf("Expected %d total IDs, got %d", expectedCount, count)
	}
}

func TestReset(t *testing.T) {
	Reset()
	
	// Generate some IDs
	_, err := GenerateBatch(10)
	if err != nil {
		t.Fatalf("GenerateBatch() failed: %v", err)
	}
	
	if Count() != 10 {
		t.Errorf("Expected count 10 before reset, got %d", Count())
	}
	
	Reset()
	
	if Count() != 0 {
		t.Errorf("Expected count 0 after reset, got %d", Count())
	}
}

func TestCount(t *testing.T) {
	Reset()
	
	tests := []struct {
		name     string
		generate int
		want     int
	}{
		{
			name:     "zero IDs",
			generate: 0,
			want:     0,
		},
		{
			name:     "10 IDs",
			generate: 10,
			want:     10,
		},
		{
			name:     "100 IDs",
			generate: 100,
			want:     100,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			Reset()
			
			if tt.generate > 0 {
				_, err := GenerateBatch(tt.generate)
				if err != nil {
					t.Fatalf("GenerateBatch() failed: %v", err)
				}
			}
			
			if got := Count(); got != tt.want {
				t.Errorf("Count() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExists(t *testing.T) {
	Reset()
	
	id, err := Generate()
	if err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}
	
	tests := []struct {
		name string
		id   CardID
		want bool
	}{
		{
			name: "existing ID",
			id:   id,
			want: true,
		},
		{
			name: "non-existing ID",
			id:   "ZZZZZ",
			want: false,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Exists(tt.id); got != tt.want {
				t.Errorf("Exists() = %v, want %v for ID %q", got, tt.want, tt.id)
			}
		})
	}
}

func TestCardID_String(t *testing.T) {
	tests := []struct {
		name string
		id   CardID
		want string
	}{
		{
			name: "simple ID",
			id:   "A2B3C",
			want: "A2B3C",
		},
		{
			name: "all letters",
			id:   "ABCDE",
			want: "ABCDE",
		},
		{
			name: "all numbers",
			id:   "23456",
			want: "23456",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.id.String(); got != tt.want {
				t.Errorf("CardID.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Benchmark tests
func BenchmarkGenerate(b *testing.B) {
	Reset()
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		_, err := Generate()
		if err != nil {
			b.Fatalf("Generate() failed: %v", err)
		}
	}
}

func BenchmarkGenerateBatch_10(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Reset()
		_, err := GenerateBatch(10)
		if err != nil {
			b.Fatalf("GenerateBatch() failed: %v", err)
		}
	}
}

func BenchmarkGenerateBatch_100(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Reset()
		_, err := GenerateBatch(100)
		if err != nil {
			b.Fatalf("GenerateBatch() failed: %v", err)
		}
	}
}

func BenchmarkGenerateBatch_1000(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Reset()
		_, err := GenerateBatch(1000)
		if err != nil {
			b.Fatalf("GenerateBatch() failed: %v", err)
		}
	}
}

func BenchmarkIsValid(b *testing.B) {
	id := CardID("A2B3C")
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		_ = id.IsValid()
	}
}

func BenchmarkExists(b *testing.B) {
	Reset()
	id, _ := Generate()
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		_ = Exists(id)
	}
}

// Test character set coverage
func TestCharsetCoverage(t *testing.T) {
	Reset()
	
	const iterations = 10000
	charCounts := make(map[rune]int)
	
	for i := 0; i < iterations; i++ {
		id, err := Generate()
		if err != nil {
			t.Fatalf("Generate() failed: %v", err)
		}
		
		for _, char := range id.String() {
			charCounts[char]++
		}
	}
	
	// Verify all charset characters appear at least once
	for _, char := range charset {
		if charCounts[rune(char)] == 0 {
			t.Errorf("Character %q never appeared in %d iterations", char, iterations)
		}
	}
	
	// Verify no invalid characters appear
	for char := range charCounts {
		if !strings.ContainsRune(charset, char) {
			t.Errorf("Invalid character %q appeared in generated IDs", char)
		}
	}
}
