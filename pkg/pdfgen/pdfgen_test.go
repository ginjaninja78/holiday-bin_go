package pdfgen

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/jung-kurt/gofpdf"
)

const (
	testMaxPageKB = DefaultPageKB
)

func TestGenerateCard(t *testing.T) {
	gen := NewGenerator(1)
	images := buildTestImages(t, 24)

	data, err := gen.GenerateCard(images, "CARD1")
	if err != nil {
		t.Fatalf("GenerateCard failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatalf("expected pdf data")
	}
	if len(data) > testMaxPageKB*1024 {
		t.Fatalf("expected pdf under %dKB, got %dKB", testMaxPageKB, len(data)/1024)
	}
}

func TestGenerateCardPageLimitExceeded(t *testing.T) {
	gen := NewGenerator(1)
	gen.pageLimitKB = 1
	images := buildTestImages(t, 24)
	if _, err := gen.GenerateCard(images, "SMALL"); err == nil {
		t.Fatalf("expected page size error when limit tiny")
	}
}

func TestGenerateBatch(t *testing.T) {
	gen := NewGenerator(3)
	outputDir := t.TempDir()
	gen.SetOutputDir(outputDir)
	images := buildTestImages(t, 30)

	var mu sync.Mutex
	progressCalls := make([]int, 0)

	progress := func(done, total int) {
		mu.Lock()
		progressCalls = append(progressCalls, done)
		mu.Unlock()
		if total != 5 {
			t.Errorf("expected total 5, got %d", total)
		}
	}

	paths, err := gen.GenerateBatch(images, 3, 5, progress)
	if err != nil {
		t.Fatalf("GenerateBatch failed: %v", err)
	}
	if len(paths) != 5 {
		t.Fatalf("expected 5 pdfs, got %d", len(paths))
	}
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatalf("stat failed for %s: %v", p, err)
		}
		if info.Size() > int64(3*testMaxPageKB*1024) {
			t.Fatalf("pdf %s too large: %d bytes", p, info.Size())
		}
	}

	if len(progressCalls) == 0 || progressCalls[len(progressCalls)-1] != 5 {
		t.Fatalf("progress callback not invoked correctly: %+v", progressCalls)
	}
}

func TestCompressionQuality(t *testing.T) {
	gen := NewGenerator(1)
	imgPath := buildLargeImage(t)

	data, err := gen.compressImage(imgPath)
	if err != nil {
		t.Fatalf("compressImage failed: %v", err)
	}
	if len(data) == 0 || len(data) > DefaultTargetImageKB*1024 {
		t.Fatalf("unexpected compressed size: %d", len(data))
	}

	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode compressed jpeg failed: %v", err)
	}
	if cfg.Width != resizedDimension || cfg.Height != resizedDimension {
		t.Fatalf("expected resized dimensions %dx%d, got %dx%d", resizedDimension, resizedDimension, cfg.Width, cfg.Height)
	}

	// Second call should hit cache.
	data2, err := gen.compressImage(imgPath)
	if err != nil {
		t.Fatalf("second compressImage failed: %v", err)
	}
	if !bytes.Equal(data, data2) {
		t.Fatalf("expected cached data to match")
	}
}

func TestGenerateBatchHeavy(t *testing.T) {
	gen := NewGenerator(8)
	gen.SetOutputDir(t.TempDir())
	images := buildTestImages(t, 24)

	start := time.Now()
	paths, err := gen.GenerateBatch(images, 10, 200, nil)
	if err != nil {
		t.Fatalf("GenerateBatch heavy failed: %v", err)
	}
	if len(paths) != 200 {
		t.Fatalf("expected 200 generated files, got %d", len(paths))
	}

	// Spot check a handful for size constraints.
	for i := 0; i < 5; i++ {
		info, err := os.Stat(paths[i])
		if err != nil {
			t.Fatalf("stat failed: %v", err)
		}
		if info.Size() > int64(10*testMaxPageKB*1024) {
			t.Fatalf("pdf exceeds limit: %d", info.Size())
		}
	}

	if elapsed := time.Since(start); elapsed > 45*time.Second {
		t.Fatalf("heavy batch took too long: %s", elapsed)
	}
}

func TestGenerateCardInsufficientImages(t *testing.T) {
	gen := NewGenerator(1)
	images := buildTestImages(t, 10)
	if _, err := gen.GenerateCard(images, "SHORT"); err == nil {
		t.Fatalf("expected error for insufficient images")
	}
}

func TestGenerateBatchInvalidInput(t *testing.T) {
	gen := NewGenerator(1)
	images := buildTestImages(t, 24)
	if _, err := gen.GenerateBatch(images, 0, 1, nil); err == nil {
		t.Fatalf("expected error for invalid games")
	}
	if _, err := gen.GenerateBatch(images, 1, 0, nil); err == nil {
		t.Fatalf("expected error for invalid players")
	}
}

func TestCompressImageMissingFile(t *testing.T) {
	gen := NewGenerator(1)
	if _, err := gen.compressImage("does-not-exist.png"); err == nil {
		t.Fatalf("expected error for missing file")
	}
}

func TestCompressImageTinyLimit(t *testing.T) {
	gen := NewGenerator(1)
	gen.targetImageKB = 0
	path := buildLargeImage(t)
	if _, err := gen.compressImage(path); err == nil {
		t.Fatalf("expected compression failure with tiny limit")
	}
}

func TestGenerateBatchFailsOnCompression(t *testing.T) {
	gen := NewGenerator(2)
	gen.SetOutputDir(t.TempDir())
	gen.targetImageKB = 1
	images := buildLargeImages(t, 5)
	if _, err := gen.GenerateBatch(images, 1, 2, nil); err == nil {
		t.Fatalf("expected batch failure due to compression limit")
	}
}

func TestNewGeneratorDefaults(t *testing.T) {
	gen := NewGenerator(0)
	if gen.workers != defaultWorkers {
		t.Fatalf("expected default workers %d, got %d", defaultWorkers, gen.workers)
	}
	if gen.targetImageKB != DefaultTargetImageKB || gen.pageLimitKB != DefaultPageKB {
		t.Fatalf("expected default limits, got %d/%d", gen.targetImageKB, gen.pageLimitKB)
	}
}

func TestSetOutputDirNoop(t *testing.T) {
	gen := NewGenerator(1)
	orig := gen.outputDir
	gen.SetOutputDir("")
	if gen.outputDir != orig {
		t.Fatalf("expected output dir unchanged on empty input")
	}
}

func TestGenerateCardDefaultID(t *testing.T) {
	gen := NewGenerator(1)
	images := buildTestImages(t, 24)
	if _, err := gen.GenerateCard(images, ""); err != nil {
		t.Fatalf("expected default ID path to succeed: %v", err)
	}
}

func buildTestImages(t *testing.T, count int) []string {
	t.Helper()
	dir := t.TempDir()
	paths := make([]string, count)
	for i := 0; i < count; i++ {
		img := image.NewRGBA(image.Rect(0, 0, 200, 200))
		img.Set(0, 0, color.RGBA{R: uint8(10 * i), G: 100, B: 200, A: 255})
		path := filepath.Join(dir, fmt.Sprintf("img-%d.png", i))
		file, err := os.Create(path)
		if err != nil {
			t.Fatalf("create image failed: %v", err)
		}
		if err := png.Encode(file, img); err != nil {
			file.Close()
			t.Fatalf("encode failed: %v", err)
		}
		file.Close()
		paths[i] = path
	}
	return paths
}

func buildLargeImage(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "large.png")
	img := image.NewRGBA(image.Rect(0, 0, 500, 500))
	for x := 0; x < 500; x++ {
		for y := 0; y < 500; y++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 150, A: 255})
		}
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create file failed: %v", err)
	}
	if err := png.Encode(file, img); err != nil {
		file.Close()
		t.Fatalf("encode png failed: %v", err)
	}
	file.Close()
	return path
}

func buildLargeImages(t *testing.T, count int) []string {
	t.Helper()
	paths := make([]string, count)
	for i := 0; i < count; i++ {
		paths[i] = buildLargeImage(t)
	}
	return paths
}

func TestBuildPlayerPDFCompressionError(t *testing.T) {
	gen := NewGenerator(1)
	gen.targetImageKB = 1
	images := buildLargeImages(t, 24)
	pdf := gofpdf.New("P", "mm", "Letter", "")
	if err := gen.addCardPage(pdf, images, "CARD"); err == nil {
		t.Fatalf("expected addCardPage to fail with tiny compression limit")
	}
}
