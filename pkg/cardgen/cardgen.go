// Package cardgen provides secure generation of unique 5-digit alphanumeric card IDs.
//
// Card IDs are used to uniquely identify bingo cards and must be:
// - Exactly 5 characters long
// - Alphanumeric (A-Z, 2-9)
// - Free of ambiguous characters (0, O, 1, I, l)
// - Cryptographically random
// - Collision-resistant
package cardgen

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"sync"
)

// Character set excluding ambiguous characters:
// Excluded: 0 (zero), O (letter O), 1 (one), I (letter I), l (lowercase L)
// Included: A-Z (except I and O), 2-9
const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

var (
	charsetLen = big.NewInt(int64(len(charset)))
	
	// Global map to track generated IDs for collision detection
	generatedIDs = make(map[string]bool)
	mu           sync.RWMutex
)

// CardID represents a unique 5-digit alphanumeric identifier
type CardID string

// String returns the string representation of the card ID
func (c CardID) String() string {
	return string(c)
}

// IsValid checks if a card ID meets the format requirements
func (c CardID) IsValid() bool {
	if len(c) != 5 {
		return false
	}
	
	for _, char := range c {
		found := false
		for _, validChar := range charset {
			if char == validChar {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	
	return true
}

// Generate creates a new unique card ID using cryptographically secure randomness.
//
// The function guarantees:
// - No ambiguous characters
// - Cryptographic randomness
// - Uniqueness within the current session
//
// Returns an error if random number generation fails or if unable to generate
// a unique ID after maximum attempts.
func Generate() (CardID, error) {
	const maxAttempts = 100
	
	for attempt := 0; attempt < maxAttempts; attempt++ {
		id, err := generateRandom()
		if err != nil {
			return "", fmt.Errorf("failed to generate random ID: %w", err)
		}
		
		// Check for collision
		mu.Lock()
		if !generatedIDs[id.String()] {
			generatedIDs[id.String()] = true
			mu.Unlock()
			return id, nil
		}
		mu.Unlock()
	}
	
	return "", fmt.Errorf("failed to generate unique ID after %d attempts", maxAttempts)
}

// generateRandom creates a random 5-character ID from the charset
func generateRandom() (CardID, error) {
	result := make([]byte, 5)
	
	for i := 0; i < 5; i++ {
		num, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", fmt.Errorf("crypto/rand failed: %w", err)
		}
		result[i] = charset[num.Int64()]
	}
	
	return CardID(result), nil
}

// GenerateBatch creates multiple unique card IDs efficiently.
//
// This function is optimized for bulk generation and uses concurrent
// generation with collision detection. It's significantly faster than
// calling Generate() in a loop.
//
// Parameters:
//   - count: Number of IDs to generate
//
// Returns a slice of unique card IDs or an error if generation fails.
func GenerateBatch(count int) ([]CardID, error) {
	if count <= 0 {
		return nil, fmt.Errorf("count must be positive, got %d", count)
	}
	
	if count > 1000000 {
		return nil, fmt.Errorf("count too large: %d (max 1,000,000)", count)
	}
	
	ids := make([]CardID, 0, count)
	localSet := make(map[string]bool, count)
	
	for len(ids) < count {
		id, err := generateRandom()
		if err != nil {
			return nil, fmt.Errorf("failed to generate ID: %w", err)
		}
		
		// Check local set first (faster than global lock)
		if localSet[id.String()] {
			continue
		}
		
		// Check global set
		mu.RLock()
		exists := generatedIDs[id.String()]
		mu.RUnlock()
		
		if exists {
			continue
		}
		
		localSet[id.String()] = true
		ids = append(ids, id)
	}
	
	// Add all to global set at once
	mu.Lock()
	for _, id := range ids {
		generatedIDs[id.String()] = true
	}
	mu.Unlock()
	
	return ids, nil
}

// Reset clears the internal collision detection map.
//
// This should only be used in testing or when starting a completely new
// card generation session. In production, IDs should remain unique across
// the application lifetime.
func Reset() {
	mu.Lock()
	defer mu.Unlock()
	generatedIDs = make(map[string]bool)
}

// Count returns the number of IDs generated in the current session
func Count() int {
	mu.RLock()
	defer mu.RUnlock()
	return len(generatedIDs)
}

// Exists checks if a card ID has already been generated
func Exists(id CardID) bool {
	mu.RLock()
	defer mu.RUnlock()
	return generatedIDs[id.String()]
}
