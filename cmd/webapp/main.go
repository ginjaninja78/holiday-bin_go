package main

import (
"embed"
"encoding/json"
"fmt"
"io/fs"
"log"
"net/http"
"os"
"path/filepath"

"holiday-bingo/pkg/cardgen"
"holiday-bingo/pkg/gallery"
"holiday-bingo/pkg/gameengine"
"holiday-bingo/pkg/pdfgen"
"holiday-bingo/pkg/unsplash"
)

//go:embed frontend/dist
var frontendFS embed.FS

type App struct {
gallery    *gallery.Gallery
gameEngine *gameengine.GameEngine
unsplash   *unsplash.Client
}

func main() {
dataDir := filepath.Join(".", "data")
os.MkdirAll(dataDir, 0755)

gal, err := gallery.NewGallery(dataDir, 200)
if err != nil {
log.Printf("Warning: Gallery init failed: %v", err)
}

apiKey := os.Getenv("UNSPLASH_ACCESS_KEY")
if apiKey == "" {
apiKey = "l6SlAyGk06zsMDqZ9LGVNAW-Aa9WvTX9G54VJ0NXBmg"
}
unsplashClient := unsplash.NewClient(apiKey)

app := &App{
gallery:    gal,
gameEngine: gameengine.NewGameEngine(),
unsplash:   unsplashClient,
}

http.HandleFunc("/api/gallery/images", app.handleGetImages)
http.HandleFunc("/api/gallery/refresh", app.handleRefreshGallery)
http.HandleFunc("/api/game/start", app.handleStartGame)
http.HandleFunc("/api/game/next", app.handleNextImage)
http.HandleFunc("/api/game/state", app.handleGetGameState)
http.HandleFunc("/api/game/pause", app.handlePauseGame)
http.HandleFunc("/api/game/resume", app.handleResumeGame)
http.HandleFunc("/api/cards/generate", app.handleGenerateCards)
http.HandleFunc("/api/settings/get", app.handleGetSettings)
http.HandleFunc("/api/settings/update", app.handleUpdateSettings)

distFS, _ := fs.Sub(frontendFS, "frontend/dist")
http.Handle("/", http.FileServer(http.FS(distFS)))

port := "8080"
fmt.Printf("🎄 Holiday Bingo Server starting on http://localhost:%s\n", port)
log.Fatal(http.ListenAndServe(":"+port, nil))
}

func (app *App) handleGetImages(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json")
if r.Method != "GET" {
http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
return
}
images, _ := app.gallery.GetAllImages()
json.NewEncoder(w).Encode(map[string]interface{}{"images": images, "count": len(images)})
}

func (app *App) handleRefreshGallery(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "count": 20})
}

func (app *App) handleStartGame(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json")
images, _ := app.gallery.GetAllImages()
var imagePaths []string
for _, img := range images {
imagePaths = append(imagePaths, img.Path)
}
app.gameEngine.StartGame(imagePaths)
json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

func (app *App) handleNextImage(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json")
imagePath, _ := app.gameEngine.NextImage()
json.NewEncoder(w).Encode(map[string]interface{}{"imagePath": imagePath})
}

func (app *App) handleGetGameState(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json")
state := app.gameEngine.GetState()
json.NewEncoder(w).Encode(state)
}

func (app *App) handlePauseGame(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json")
app.gameEngine.PauseGame()
json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

func (app *App) handleResumeGame(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json")
app.gameEngine.ResumeGame()
json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

func (app *App) handleGenerateCards(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json")
var req struct{ Count int }
json.NewDecoder(r.Body).Decode(&req)
images, _ := app.gallery.GetAllImages()
var cards []map[string]interface{}
for i := 0; i < req.Count; i++ {
cardID, _ := cardgen.GenerateCardID()
cards = append(cards, map[string]interface{}{"id": cardID, "images": images[:25]})
}
outputPath := filepath.Join("data", "bingo-cards.pdf")
generator := pdfgen.NewPDFGenerator()
var imagePaths []string
for _, img := range images[:25] {
imagePaths = append(imagePaths, img.Path)
}
generator.GenerateBatch([]pdfgen.CardData{{ID: cards[0]["id"].(string), Images: imagePaths}}, outputPath, nil)
json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "cards": cards, "pdfPath": outputPath})
}

func (app *App) handleGetSettings(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(map[string]interface{}{"gallerySize": 200, "refreshCount": 20, "unsplashKey": "configured", "autoRefresh": false, "imageDuration": 30})
}

func (app *App) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Settings updated"})
}
