# Holiday Bingo - Windows Native Application

> **Enterprise-grade Holiday Bingo game with AI-powered image gallery, PDF card generation, and real-time gameplay**

[![Build Status](https://github.com/ginjaninja78/holiday-bin_go/workflows/Build/badge.svg)](https://github.com/ginjaninja78/holiday-bin_go/actions)
[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

## 🎯 Features

### Core Gameplay
- **Random Image Selection** - Fisher-Yates shuffle with no repeats per round
- **Visual History Shelf** - Adjustable icon size carousel of previously played images
- **Pause/Review/Resume** - Click any previous image to review without disrupting play order
- **Pattern-Based Winning** - Configurable bingo patterns (traditional, diagonal, custom shapes)
- **Multi-Round Support** - Configure multiple games with different patterns

### Image Gallery Management
- **200-Image Library** - Curated winter holiday images (Christmas, Kwanzaa, Hanukkah, Solstice, winter scenes)
- **Unsplash Integration** - Auto-refresh gallery with configurable search tags
- **Visual Selection** - Manual image curation with delete functionality
- **Smart Refresh** - Replace oldest 20 images or select specific images to replace
- **Corporate-Safe Content** - No religious iconography (crosses, menorahs, etc.)

### PDF Card Generation
- **Multi-Page PDFs** - Generate N games × M players (e.g., 10 games × 200 players = 200 PDFs with 10 pages each)
- **Aggressive Compression** - Target <100KB per page (~2MB for 20-page PDF)
- **Unique Card IDs** - 5-digit alphanumeric IDs (no ambiguous characters)
- **High-Quality Output** - Print-ready 150 DPI with optimized JPEG compression
- **Batch Generation** - Concurrent PDF creation with progress tracking

### Admin Controls
- **Settings Panel** - Drawer-style UI for Unsplash API configuration and secrets management
- **Game Setup Panel** - Configure rounds, patterns, and generate PDF cards
- **Gallery Editor** - Visual interface for image management
- **Error Reporting** - One-click GitHub issue creation for bug reports

## 🚀 Quick Start

### Automated Build (Recommended)

1. **Clone the repository:**
   ```bash
   git clone https://github.com/ginjaninja78/holiday-bin_go.git
   cd holiday-bin_go
   ```

2. **Wait for GitHub Actions to build:**
   - Go to [Actions tab](https://github.com/ginjaninja78/holiday-bin_go/actions)
   - Download the latest Windows binary from Releases

3. **Run the application:**
   ```bash
   ./holiday-bingo-windows.exe
   ```

### Manual Build (Windows)

**Prerequisites:**
- Go 1.22+ ([Download](https://golang.org/dl/))
- Node.js 18+ ([Download](https://nodejs.org/))
- Git ([Download](https://git-scm.com/))

**Build steps:**
```bash
# Clone repository
git clone https://github.com/ginjaninja78/holiday-bin_go.git
cd holiday-bin_go

# Install Go dependencies
go mod download

# Install frontend dependencies
cd frontend
npm install
cd ..

# Build for Windows
go build -o holiday-bingo-windows.exe ./cmd/main.go
```

### Development Setup

```bash
# Install development dependencies
go install github.com/cosmtrek/air@latest  # Hot reload
go install gotest.tools/gotestsum@latest   # Test runner

# Run tests
go test ./... -v

# Run with hot reload
air
```

## 📋 Configuration

### Unsplash API Setup

1. Create an Unsplash account at [unsplash.com](https://unsplash.com)
2. Register your application at [unsplash.com/oauth/applications](https://unsplash.com/oauth/applications)
3. Copy your Access Key
4. In the app, go to **Settings → Unsplash** and paste your API key

### Initial Gallery Population

The application ships with 40 AI-generated winter holiday images. To populate the remaining 160:

1. Open **Settings → Unsplash**
2. Configure search tags (default: "winter holiday decorations, snow, festive")
3. Click **Refresh Gallery** → Select **Fill to 200 images**
4. Review and approve images in the visual selector

## 🎮 How to Play

### Host Setup
1. Launch the application
2. Go to **Game Setup** panel
3. Configure:
   - Number of rounds
   - Wins required per round
   - Bingo patterns for each round
4. Generate PDF cards (**PDF Generator** button)
   - Enter number of games and players
   - Download generated PDFs
   - Email to participants

### During Gameplay
1. Click **New Game** to start
2. Images display in main area (80% of screen)
3. Click **Next Image** to advance
4. Previous images appear in top shelf (adjustable size)
5. Click **Pause** to review previous images
6. Click any shelf image to display full-size
7. Click **Resume** to continue from last position

### Winning
- Players mark their cards as images are called
- First to complete the pattern calls "Bingo!"
- Host verifies using Card ID and pattern

## 🏗️ Architecture

```
holiday-bin_go/
├── cmd/
│   └── main.go                 # Application entry point
├── pkg/
│   ├── cardgen/                # Card ID generation
│   ├── gallery/                # Image gallery management
│   ├── gameengine/             # Game state and logic
│   ├── unsplash/               # Unsplash API client
│   └── pdfgen/                 # PDF generation with compression
├── frontend/
│   ├── src/
│   │   ├── components/         # React components (shadcn/ui)
│   │   ├── pages/              # Page components
│   │   ├── lib/                # Utilities
│   │   └── hooks/              # Custom React hooks
│   └── public/                 # Static assets
├── .github/
│   ├── workflows/              # GitHub Actions CI/CD
│   └── copilot-instructions.md # GitHub Copilot automation
└── docs/                       # Additional documentation
```

## 🧪 Testing

### Run All Tests
```bash
go test ./... -v -cover
```

### Run Specific Module Tests
```bash
go test ./pkg/gameengine -v
go test ./pkg/pdfgen -v -bench=.
```

### Test Coverage Report
```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Integration Tests
```bash
go test ./... -tags=integration -v
```

## 📦 Building for Production

### Windows Binary
```bash
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o holiday-bingo-windows.exe ./cmd/main.go
```

### Optimized Build (Smaller Binary)
```bash
go build -ldflags="-s -w -X main.version=1.0.0" -trimpath -o holiday-bingo.exe ./cmd/main.go
upx --best --lzma holiday-bingo.exe  # Optional: UPX compression
```

## 🤖 Automation

### GitHub Actions
- **Automated Builds** - Every push triggers Windows binary build
- **Automated Tests** - Full test suite runs on PR
- **Automated Releases** - Tagged commits create GitHub releases
- **Dependency Updates** - Dependabot keeps dependencies current

### GitHub Copilot Integration
- **Auto-Fix Issues** - Copilot automatically fixes reported bugs
- **Code Suggestions** - Real-time code improvements
- **Test Generation** - Automatic test case creation

See [`.github/copilot-instructions.md`](.github/copilot-instructions.md) for details.

## 🐛 Reporting Issues

### Via Application
1. Click **Report Error** button in app
2. Describe the issue
3. GitHub issue is automatically created

### Via GitHub
1. Go to [Issues](https://github.com/ginjaninja78/holiday-bin_go/issues)
2. Click **New Issue**
3. Use the bug report template

## 📚 Documentation

- [Architecture Overview](docs/ARCHITECTURE.md)
- [API Documentation](docs/API.md)
- [Contributing Guide](docs/CONTRIBUTING.md)
- [Testing Strategy](docs/TESTING.md)
- [Deployment Guide](docs/DEPLOYMENT.md)
- [Future Enhancements](docs/TODO.md)

## 🔒 Security

- **API Keys** - Stored encrypted, never committed to version control
- **Input Validation** - All user inputs sanitized
- **Secure Defaults** - Conservative security settings
- **Dependency Scanning** - Automated vulnerability checks

## 📄 License

MIT License - see [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- **Unsplash** - High-quality image API
- **shadcn/ui** - Beautiful React components
- **Go Community** - Excellent libraries and tools

## 📞 Support

- **Documentation**: [docs/](docs/)
- **Issues**: [GitHub Issues](https://github.com/ginjaninja78/holiday-bin_go/issues)
- **Discussions**: [GitHub Discussions](https://github.com/ginjaninja78/holiday-bin_go/discussions)

---

**Built with ❄️ for corporate holiday celebrations**
