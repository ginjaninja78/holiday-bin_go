package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	// Serve the built frontend
	distPath := filepath.Join("temp-working-extract", "holiday-bingo-export", "dist", "public")
	
	// Check if dist exists
	if _, err := os.Stat(distPath); os.IsNotExist(err) {
		log.Fatalf("Frontend build not found at: %s\nPlease run: cd temp-working-extract/holiday-bingo-export && npm run build", distPath)
	}

	fs := http.FileServer(http.Dir(distPath))
	http.Handle("/", fs)

	port := "3000"
	fmt.Printf("🎄 Holiday Bingo running at http://localhost:%s\n", port)
	fmt.Println("📝 Note: This is the working web version. Backend API integration pending.")
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
