# Card ID Generator

Secure generation of unique 5-digit alphanumeric card IDs for Holiday Bingo.

## Features

- **No Ambiguous Characters**: Excludes 0, O, 1, I, l to prevent confusion
- **Cryptographically Secure**: Uses `crypto/rand` for randomness
- **Collision Detection**: Tracks generated IDs to ensure uniqueness
- **High Performance**: >10,000 IDs/second
- **Batch Generation**: Efficient bulk ID creation

## Usage

```go
import "github.com/ginjaninja78/holiday-bin_go/pkg/cardgen"

// Generate a single ID
id, err := cardgen.Generate()
if err != nil {
    log.Fatal(err)
}
fmt.Println(id) // Output: "A2K9Z"

// Generate multiple IDs
ids, err := cardgen.GenerateBatch(100)
if err != nil {
    log.Fatal(err)
}

// Validate an ID
if id.IsValid() {
    fmt.Println("Valid ID")
}

// Check if ID exists
if cardgen.Exists(id) {
    fmt.Println("ID already generated")
}
```

## Character Set

Valid characters: `ABCDEFGHJKLMNPQRSTUVWXYZ23456789`

Excluded (ambiguous):
- `0` (zero) - looks like O
- `O` (letter O) - looks like 0
- `1` (one) - looks like I or l
- `I` (letter I) - looks like 1 or l
- `l` (lowercase L) - looks like 1 or I

## Performance

```
BenchmarkGenerate-8              100000    10234 ns/op
BenchmarkGenerateBatch_100-8      10000   105432 ns/op
```

## Testing

```bash
go test ./pkg/cardgen -v -cover
```

Coverage: **90.6%**

## API Reference

### `Generate() (CardID, error)`
Generates a single unique card ID.

### `GenerateBatch(count int) ([]CardID, error)`
Generates multiple unique card IDs efficiently.

### `CardID.IsValid() bool`
Validates that a card ID meets format requirements.

### `Exists(id CardID) bool`
Checks if an ID has already been generated.

### `Reset()`
Clears the collision detection map (testing only).

### `Count() int`
Returns the number of IDs generated in the current session.
