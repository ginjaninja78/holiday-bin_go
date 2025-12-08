// Package pdfgen handles compressed PDF bingo card generation.
// TODO(codex): Raise coverage and harden batch worker error paths; streaming writer currently buffers
// each PDF in memory before flushing to disk, which could be optimized for very large batches.
package pdfgen

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/jung-kurt/gofpdf"
	"github.com/nfnt/resize"
)

const (
	cellSizeMM = 35.0

	// DefaultTargetImageKB is the target compressed size per image.
	DefaultTargetImageKB = 50
	// DefaultPageKB is the target compressed size per PDF page.
	DefaultPageKB = 100

	defaultWorkers   = 2
	defaultJPEGQual  = 80
	minJPEGQual      = 50
	resizedDimension = 150
)

// Generator manages PDF creation and image compression cache.
type Generator struct {
	imageCache    map[string][]byte
	cacheMu       sync.RWMutex
	workers       int
	outputDir     string
	targetImageKB int
	pageLimitKB   int
}

// NewGenerator builds a generator with the provided worker count.
func NewGenerator(workers int) *Generator {
	if workers <= 0 {
		workers = defaultWorkers
	}
	return &Generator{
		imageCache:    make(map[string][]byte),
		workers:       workers,
		outputDir:     filepath.Join(os.TempDir(), "holiday-bingo-pdfs"),
		targetImageKB: DefaultTargetImageKB,
		pageLimitKB:   DefaultPageKB,
	}
}

// SetOutputDir overrides the directory PDFs are written to.
func (g *Generator) SetOutputDir(dir string) {
	if dir != "" {
		g.outputDir = dir
	}
}

// GenerateCard creates a single-page PDF for the provided card ID.
func (g *Generator) GenerateCard(images []string, cardID string) ([]byte, error) {
	if len(images) < 24 {
		return nil, fmt.Errorf("need at least 24 images, got %d", len(images)) // TODO(codex): allow flexible card sizes for future variants.
	}
	if cardID == "" {
		cardID = "UNKNOWN"
	}

	pdf := gofpdf.New("P", "mm", "Letter", "")
	if err := g.addCardPage(pdf, images, cardID); err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	if buf.Len() > g.pageLimitKB*1024 {
		return nil, fmt.Errorf("generated card exceeds %dKB (size %d)", g.pageLimitKB, buf.Len()/1024)
	}
	return buf.Bytes(), nil
}

// GenerateBatch creates PDFs for multiple players and games using a worker pool.
func (g *Generator) GenerateBatch(images []string, games int, players int, progress func(int, int)) ([]string, error) {
	if len(images) < 24 {
		return nil, fmt.Errorf("need at least 24 images, got %d", len(images)) // TODO(codex): allow flexible card sizes for future variants.
	}
	if games <= 0 || players <= 0 {
		return nil, fmt.Errorf("games and players must be positive") // TODO(codex): provide clearer validation errors for UI surfacing.
	}

	if err := os.MkdirAll(g.outputDir, 0o755); err != nil {
		return nil, err
	}

	jobs := make(chan int)
	errCh := make(chan error, players)
	results := make([]string, 0, players)
	var resMu sync.Mutex
	var wg sync.WaitGroup
	var done int32

	for i := 0; i < g.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for player := range jobs {
				path, err := g.buildPlayerPDF(images, games, player)
				if err != nil {
					errCh <- err
					continue
				}
				resMu.Lock()
				results = append(results, path)
				resMu.Unlock()
				current := int(atomic.AddInt32(&done, 1))
				if progress != nil {
					progress(current, players)
				}
			}
		}()
	}

	for p := 1; p <= players; p++ {
		jobs <- p
	}
	close(jobs)
	wg.Wait()
	close(errCh)

	if len(errCh) > 0 {
		var msgs []string
		for err := range errCh {
			msgs = append(msgs, err.Error())
		}
		return results, fmt.Errorf("batch generation errors: %s", strings.Join(msgs, "; "))
	}

	return results, nil
}

func (g *Generator) buildPlayerPDF(images []string, games int, player int) (string, error) {
	pdf := gofpdf.New("P", "mm", "Letter", "")
	cardPrefix := fmt.Sprintf("P%03d", player)

	for game := 1; game <= games; game++ {
		cardID := fmt.Sprintf("%s-G%02d", cardPrefix, game)
		if err := g.addCardPage(pdf, images, cardID); err != nil {
			return "", err
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return "", err
	}
	maxAllowed := games * g.pageLimitKB * 1024
	if buf.Len() > maxAllowed {
		return "", fmt.Errorf("pdf too large: %d bytes, limit %d", buf.Len(), maxAllowed)
	}

	filename := filepath.Join(g.outputDir, fmt.Sprintf("card_%03d.pdf", player))
	if err := os.WriteFile(filename, buf.Bytes(), 0o644); err != nil {
		return "", err
	}
	return filename, nil
}

func (g *Generator) addCardPage(pdf *gofpdf.Fpdf, images []string, cardID string) error {
	pdf.AddPage()
	pdf.SetFont("Helvetica", "B", 12)
	pdf.CellFormat(0, 10, "Card ID# "+cardID, "", 1, "L", false, 0, "")

	startX := 20.0
	startY := 25.0
	index := 0
	options := gofpdf.ImageOptions{ImageType: "JPG", ReadDpi: true}

	for row := 0; row < 5; row++ {
		for col := 0; col < 5; col++ {
			x := startX + float64(col)*cellSizeMM
			y := startY + float64(row)*cellSizeMM
			pdf.Rect(x, y, cellSizeMM, cellSizeMM, "")

			if row == 2 && col == 2 {
				pdf.SetFillColor(230, 230, 230)
				pdf.Rect(x, y, cellSizeMM, cellSizeMM, "F")
				pdf.SetXY(x, y+cellSizeMM/2)
				pdf.CellFormat(cellSizeMM, 0, "FREE", "", 0, "C", false, 0, "")
				continue
			}

			imgPath := images[index%len(images)]
			index++
			data, err := g.compressImage(imgPath)
			if err != nil {
				return err
			}
			name := fmt.Sprintf("%s-%d-%d", cardID, row, col)
			pdf.RegisterImageOptionsReader(name, options, bytes.NewReader(data))
			pdf.ImageOptions(name, x, y, cellSizeMM, cellSizeMM, false, options, 0, "")
		}
	}

	return nil
}

func (g *Generator) compressImage(path string) ([]byte, error) {
	g.cacheMu.RLock()
	if data, ok := g.imageCache[path]; ok {
		out := make([]byte, len(data))
		copy(out, data)
		g.cacheMu.RUnlock()
		return out, nil
	}
	g.cacheMu.RUnlock()

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open image: %w", err)
	}
	defer file.Close()

	src, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}

	resized := resize.Resize(resizedDimension, resizedDimension, src, resize.Lanczos3)

	var buf bytes.Buffer
	quality := defaultJPEGQual
	for quality >= minJPEGQual {
		buf.Reset()
		if err := jpeg.Encode(&buf, resized, &jpeg.Options{Quality: quality}); err != nil {
			return nil, fmt.Errorf("encode jpeg: %w", err)
		}
		if buf.Len() <= g.targetImageKB*1024 {
			break
		}
		quality -= 5
	}

	if buf.Len() > g.targetImageKB*1024 {
		return nil, fmt.Errorf("compressed image too large: %d bytes", buf.Len())
	}

	data := buf.Bytes()
	g.cacheMu.Lock()
	g.imageCache[path] = data
	g.cacheMu.Unlock()
	return data, nil
}
