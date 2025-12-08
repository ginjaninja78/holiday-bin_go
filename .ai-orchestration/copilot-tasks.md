# GitHub Copilot - Frontend & Integration Tasks

**Priority:** HIGH
**Time Allocation:** 45 minutes
**Framework:** Wails + React + shadcn/ui + Tailwind

---

## Setup (if not done)

```bash
cd holiday-bin_go
npm init -y
npm install --save-dev @wailsapp/wails
npm install react react-dom
npm install -D tailwindcss postcss autoprefixer
npm install @radix-ui/react-* # shadcn/ui components
```

---

## Task 1: Wails Application Setup (10 min)

**Location:** `cmd/main.go`

**Requirements:**
1. Initialize Wails app
2. Bind Go functions to frontend
3. Set up event system for real-time updates
4. Configure app metadata (name, icon, etc.)

**Example:**
```go
package main

import (
    "embed"
    "github.com/wailsapp/wails/v2"
    "github.com/wailsapp/wails/v2/pkg/options"
    "github.com/wailsapp/wails/v2/pkg/options/assetserver"
    
    "holiday-bin_go/pkg/cardgen"
    "holiday-bin_go/pkg/gameengine"
    "holiday-bin_go/pkg/gallery"
    "holiday-bin_go/pkg/pdfgen"
    "holiday-bin_go/pkg/unsplash"
)

//go:embed all:frontend/dist
var assets embed.FS

type App struct {
    ctx      context.Context
    game     *gameengine.Game
    gallery  *gallery.Gallery
    unsplash *unsplash.Client
    pdfgen   *pdfgen.Generator
}

func NewApp() *App {
    return &App{}
}

func (a *App) startup(ctx context.Context) {
    a.ctx = ctx
    // Initialize modules
}

// Wails-bound methods
func (a *App) StartGame(images []string) error {
    game, err := gameengine.NewGame(images)
    if err != nil {
        return err
    }
    a.game = game
    return a.game.Start()
}

func (a *App) NextImage() (string, bool, error) {
    return a.game.Next()
}

func (a *App) PauseGame() error {
    return a.game.Pause()
}

func (a *App) ResumeGame() error {
    return a.game.Resume()
}

func (a *App) GeneratePDFs(games int, players int) error {
    return a.pdfgen.GenerateBatch(games, players, func(current, total int) {
        // Emit progress event to frontend
        runtime.EventsEmit(a.ctx, "pdf:progress", map[string]int{
            "current": current,
            "total":   total,
        })
    })
}

func main() {
    app := NewApp()

    err := wails.Run(&options.App{
        Title:  "Holiday Bingo",
        Width:  1280,
        Height: 800,
        AssetServer: &assetserver.Options{
            Assets: assets,
        },
        OnStartup: app.startup,
        Bind: []interface{}{
            app,
        },
    })

    if err != nil {
        log.Fatal(err)
    }
}
```

---

## Task 2: React Components (25 min)

**Location:** `frontend/src/components/`

### 2.1 GameDisplay Component
```tsx
// frontend/src/components/GameDisplay.tsx
import { useState, useEffect } from 'react';
import { NextImage, PauseGame, ResumeGame } from '../../wailsjs/go/main/App';

export function GameDisplay() {
  const [currentImage, setCurrentImage] = useState<string>('');
  const [playedImages, setPlayedImages] = useState<string[]>([]);
  const [isPaused, setIsPaused] = useState(false);
  const [iconSize, setIconSize] = useState(80); // px

  const handleNext = async () => {
    const { image, finished } = await NextImage();
    if (!finished) {
      setPlayedImages(prev => [...prev, currentImage]);
      setCurrentImage(image);
    }
  };

  const handlePause = async () => {
    await PauseGame();
    setIsPaused(true);
  };

  const handleResume = async () => {
    await ResumeGame();
    setIsPaused(false);
  };

  const handleReview = (image: string) => {
    // Show image in main display area
    setCurrentImage(image);
  };

  return (
    <div className="flex flex-col h-screen">
      {/* Played Images Shelf (20%) */}
      <div className="h-[20%] border-b bg-slate-100 p-4">
        <div className="flex items-center gap-2 mb-2">
          <span className="text-sm font-medium">Played Images:</span>
          <input
            type="range"
            min="40"
            max="120"
            value={iconSize}
            onChange={(e) => setIconSize(Number(e.target.value))}
            className="w-32"
          />
          <span className="text-xs text-gray-500">{iconSize}px</span>
        </div>
        <div className="flex gap-2 overflow-x-auto">
          {playedImages.map((img, idx) => (
            <img
              key={idx}
              src={img}
              alt={`Played ${idx + 1}`}
              className="cursor-pointer hover:ring-2 hover:ring-blue-500 rounded"
              style={{ width: iconSize, height: iconSize }}
              onClick={() => handleReview(img)}
            />
          ))}
        </div>
      </div>

      {/* Main Display Area (80%) */}
      <div className="h-[80%] flex flex-col items-center justify-center p-8">
        <img
          src={currentImage}
          alt="Current"
          className="max-w-full max-h-full object-contain rounded-lg shadow-2xl"
        />
        
        <div className="mt-8 flex gap-4">
          {!isPaused ? (
            <>
              <button onClick={handleNext} className="btn btn-primary">
                Next Image
              </button>
              <button onClick={handlePause} className="btn btn-secondary">
                Pause
              </button>
            </>
          ) : (
            <button onClick={handleResume} className="btn btn-primary">
              Resume
            </button>
          )}
        </div>
      </div>
    </div>
  );
}
```

### 2.2 Settings Panel (Drawer)
```tsx
// frontend/src/components/SettingsPanel.tsx
import { Sheet, SheetContent, SheetHeader, SheetTitle } from '@/components/ui/sheet';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export function SettingsPanel({ open, onClose }: { open: boolean; onClose: () => void }) {
  const [unsplashKey, setUnsplashKey] = useState('');
  const [searchTags, setSearchTags] = useState('winter, holiday, festive');

  const handleSave = () => {
    // Save to backend
    localStorage.setItem('unsplash_key', unsplashKey);
    localStorage.setItem('search_tags', searchTags);
    onClose();
  };

  return (
    <Sheet open={open} onOpenChange={onClose}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>Settings</SheetTitle>
        </SheetHeader>
        
        <div className="space-y-4 mt-6">
          <div>
            <Label htmlFor="unsplash-key">Unsplash API Key</Label>
            <Input
              id="unsplash-key"
              type="password"
              value={unsplashKey}
              onChange={(e) => setUnsplashKey(e.target.value)}
              placeholder="Enter your Unsplash API key"
            />
          </div>
          
          <div>
            <Label htmlFor="search-tags">Search Tags</Label>
            <Input
              id="search-tags"
              value={searchTags}
              onChange={(e) => setSearchTags(e.target.value)}
              placeholder="winter, holiday, festive"
            />
          </div>
          
          <button onClick={handleSave} className="btn btn-primary w-full">
            Save Settings
          </button>
        </div>
      </SheetContent>
    </Sheet>
  );
}
```

### 2.3 Game Setup Panel (Drawer)
```tsx
// frontend/src/components/GameSetupPanel.tsx
import { Sheet } from '@/components/ui/sheet';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { GeneratePDFs } from '../../wailsjs/go/main/App';

const PATTERNS = [
  { id: 'row', name: 'Any Row', icon: '━━━━━' },
  { id: 'column', name: 'Any Column', icon: '┃' },
  { id: 'diagonal', name: 'Diagonal', icon: '╲╱' },
  { id: 'four-corners', name: 'Four Corners', icon: '┌┐└┘' },
  { id: 'full-card', name: 'Full Card', icon: '█' },
];

export function GameSetupPanel({ open, onClose }) {
  const [games, setGames] = useState(1);
  const [players, setPlayers] = useState(10);
  const [selectedPatterns, setSelectedPatterns] = useState<string[]>(['row']);
  const [generating, setGenerating] = useState(false);
  const [progress, setProgress] = useState(0);

  const handleGenerate = async () => {
    setGenerating(true);
    try {
      await GeneratePDFs(games, players);
      alert('PDFs generated successfully!');
    } catch (err) {
      alert('Error generating PDFs: ' + err);
    } finally {
      setGenerating(false);
    }
  };

  return (
    <Sheet open={open} onOpenChange={onClose}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>Game Setup</SheetTitle>
        </SheetHeader>
        
        <div className="space-y-6 mt-6">
          <div>
            <Label>Number of Games</Label>
            <Input
              type="number"
              min="1"
              max="20"
              value={games}
              onChange={(e) => setGames(Number(e.target.value))}
            />
          </div>
          
          <div>
            <Label>Number of Players</Label>
            <Input
              type="number"
              min="1"
              max="500"
              value={players}
              onChange={(e) => setPlayers(Number(e.target.value))}
            />
          </div>
          
          <div>
            <Label>Winning Patterns</Label>
            <div className="grid grid-cols-2 gap-2 mt-2">
              {PATTERNS.map(pattern => (
                <button
                  key={pattern.id}
                  className={`p-3 border rounded text-center ${
                    selectedPatterns.includes(pattern.id)
                      ? 'bg-blue-500 text-white'
                      : 'bg-white'
                  }`}
                  onClick={() => {
                    setSelectedPatterns(prev =>
                      prev.includes(pattern.id)
                        ? prev.filter(p => p !== pattern.id)
                        : [...prev, pattern.id]
                    );
                  }}
                >
                  <div className="text-2xl font-mono">{pattern.icon}</div>
                  <div className="text-xs mt-1">{pattern.name}</div>
                </button>
              ))}
            </div>
          </div>
          
          <button
            onClick={handleGenerate}
            disabled={generating}
            className="btn btn-primary w-full"
          >
            {generating ? `Generating... ${progress}%` : 'Generate PDFs'}
          </button>
        </div>
      </SheetContent>
    </Sheet>
  );
}
```

---

## Task 3: Main App Layout (10 min)

```tsx
// frontend/src/App.tsx
import { useState } from 'react';
import { GameDisplay } from './components/GameDisplay';
import { SettingsPanel } from './components/SettingsPanel';
import { GameSetupPanel } from './components/GameSetupPanel';

export default function App() {
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [setupOpen, setSetupOpen] = useState(false);

  return (
    <div className="h-screen flex flex-col">
      {/* Header */}
      <header className="bg-slate-800 text-white p-4 flex justify-between items-center">
        <h1 className="text-2xl font-bold">Holiday Bingo</h1>
        <div className="flex gap-2">
          <button onClick={() => setSetupOpen(true)} className="btn btn-sm">
            Game Setup
          </button>
          <button onClick={() => setSettingsOpen(true)} className="btn btn-sm">
            Settings
          </button>
        </div>
      </header>

      {/* Main Content */}
      <GameDisplay />

      {/* Drawers */}
      <SettingsPanel open={settingsOpen} onClose={() => setSettingsOpen(false)} />
      <GameSetupPanel open={setupOpen} onClose={() => setSetupOpen(false)} />
    </div>
  );
}
```

---

## Build Commands

```bash
# Development
wails dev

# Production build
wails build

# Windows executable will be in: build/bin/holiday-bin_go.exe
```

---

## Success Criteria

- ✅ Wails app compiles without errors
- ✅ All components render correctly
- ✅ Go ↔ React communication works
- ✅ Settings panel saves/loads data
- ✅ Game setup generates PDFs
- ✅ Game display shows images and history shelf
- ✅ Pause/resume functionality works

**Deadline:** 45 minutes from start
