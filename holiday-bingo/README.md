# Holiday Bingo - Wails Desktop Application

A Windows native desktop application for hosting Holiday Bingo games, built with Go backend and React frontend using Wails.

## Features

- 🎮 **Game Display** - Large image display with played images shelf
- ⏸️ **Pause/Resume** - Full control over game flow
- 📊 **Game State Management** - Track current and played images
- 🎨 **Modern UI** - Built with React, Tailwind CSS, and shadcn/ui components
- 🖼️ **Image Gallery** - Support for custom image collections
- 📄 **PDF Generation** - Create printable bingo cards
- ⚙️ **Settings Panel** - Configure Unsplash API and search tags

## Architecture

### Backend (Go)
- **app.go** - Main application struct with game logic
  - `StartGame(images []string)` - Initialize a new game
  - `NextImage()` - Get next random image
  - `PauseGame()` / `ResumeGame()` - Control game flow
  - `GetGameState()` - Retrieve current game state
  - `GeneratePDFs(games, players int)` - Generate PDF cards

### Frontend (React + TypeScript)
- **GameDisplay.tsx** - Main game interface with 80/20 layout
- **SettingsPanel.tsx** - Drawer for Unsplash API configuration
- **GameSetupPanel.tsx** - Drawer for game configuration and PDF generation
- **shadcn/ui components** - Button, Input, Label, Sheet (drawer)

## Live Development

To run in live development mode, run `wails dev` in the project directory. This will run a Vite development
server that will provide very fast hot reload of your frontend changes. If you want to develop in a browser
and have access to your Go methods, there is also a dev server that runs on http://localhost:34115. Connect
to this in your browser, and you can call your Go code from devtools.

## Building

To build a redistributable, production mode package, use `wails build`.

Output will be in: `build/bin/holiday-bingo.exe`

## Project Structure

```
holiday-bingo/
├── app.go                    # Go backend logic
├── main.go                   # Wails app entry point
├── go.mod                    # Go dependencies
├── wails.json                # Wails configuration
└── frontend/
    ├── src/
    │   ├── components/
    │   │   ├── GameDisplay.tsx
    │   │   ├── GameSetupPanel.tsx
    │   │   ├── SettingsPanel.tsx
    │   │   └── ui/            # shadcn/ui components
    │   ├── lib/
    │   │   └── utils.ts       # Utility functions
    │   ├── App.tsx            # Main React component
    │   └── main.tsx           # React entry point
    ├── wailsjs/               # Auto-generated Wails bindings
    └── dist/                  # Built frontend assets
```

## Configuration

You can configure the project by editing `wails.json`. More information: https://wails.io/docs/reference/project-config
