# Holiday Bingo - Quick Start Guide

## Prerequisites

Before running the application, ensure you have:

- ✅ Go 1.23+ installed
- ✅ Node.js 18+ installed
- ✅ Wails CLI installed (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)
- ✅ Windows 11 (target platform)

## Quick Start

### 1. Navigate to the Wails App Directory

```bash
cd holiday-bin_go/holiday-bingo
```

### 2. Run in Development Mode

```bash
wails dev
```

This will:
- Start the Go backend
- Start Vite dev server with hot reload
- Open the application window
- Enable browser DevTools (F12)

### 3. Test the Application

Once the app opens:

1. **Open Game Setup Panel**
   - Click "Game Setup" button in header
   - Configure number of games and players
   - Select winning patterns
   - Click "Start Game"

2. **Play the Game**
   - Click "Next Image" to advance
   - View played images in the top shelf
   - Click any played image to review it
   - Adjust icon size with the slider

3. **Control the Game**
   - Click "Pause" to pause
   - Click "Resume" to continue
   - Game state is preserved

4. **Configure Settings**
   - Click "Settings" button in header
   - Enter Unsplash API key (optional)
   - Update search tags
   - Click "Save Settings"

5. **Generate PDFs**
   - Open Game Setup panel
   - Configure games and players
   - Click "Generate PDFs"
   - Watch progress bar

## Build for Production

```bash
# Build Windows executable
wails build

# Find the executable
# Output: build/bin/holiday-bingo.exe
```

## Troubleshooting

### Frontend not loading

```bash
cd frontend
npm install
npm run build
cd ..
wails dev
```

### Go dependencies issues

```bash
go mod tidy
go mod download
```

### Wails bindings out of sync

```bash
wails generate module
```

## Development Tips

### Hot Reload

Changes to React components auto-reload. Changes to Go code require restarting `wails dev`.

### Browser DevTools

Press F12 in the app window to open DevTools for debugging React components.

### Console Logs

Backend logs appear in the terminal. Frontend logs appear in DevTools console.

## Project Structure

```
holiday-bingo/
├── app.go              # Go backend with game logic
├── main.go             # Wails app entry point
└── frontend/
    ├── src/
    │   ├── components/  # React components
    │   ├── App.tsx      # Main app
    │   └── style.css    # Tailwind styles
    └── dist/            # Built assets (auto-generated)
```

## Next Steps

1. **Integrate Backend Modules** - Connect to pkg/gallery, pkg/unsplash, pkg/pdfgen
2. **Add Real Images** - Replace mock URLs with actual image sources
3. **Implement Settings Persistence** - Save/load settings from disk
4. **Add More Features** - See TODO.md for full roadmap

## Need Help?

- 📖 Wails Documentation: https://wails.io/docs/
- 📖 React Documentation: https://react.dev/
- 📖 Tailwind CSS: https://tailwindcss.com/
- 📖 shadcn/ui: https://ui.shadcn.com/

## Success Checklist

- [ ] `wails dev` starts without errors
- [ ] Application window opens
- [ ] Game Setup panel opens and closes
- [ ] Settings panel opens and closes
- [ ] Can start a game
- [ ] Can click Next Image
- [ ] Can pause and resume
- [ ] Played images appear in shelf
- [ ] Can click played images to review
- [ ] Icon size slider works

If all items are checked, your setup is working correctly! 🎉
