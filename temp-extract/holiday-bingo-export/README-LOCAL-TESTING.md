# Holiday Bingo - Local Testing Package

This is a complete export of the Holiday Bingo host-only interface for local testing.

## 📦 What's Included

- **Complete UI Components**: All React components including PlayScreen, GalleryPanel, GameSetupPanel, SettingsPanel, and BingoVerificationDialog
- **40 Sample Images**: Pre-generated corporate-safe holiday images in `client/public/images/`
- **Game Logic**: Card generation and pattern verification modules
- **Backend Structure**: tRPC procedures, database schema, and API routes
- **Styling**: Tailwind CSS 4 configuration with custom theme

## 🚀 Quick Start

### Prerequisites
- Node.js 22.x or higher
- pnpm (recommended) or npm
- MySQL/TiDB database (for full functionality)

### Installation

```bash
# Install dependencies
pnpm install

# Set up environment variables
cp .env.example .env
# Edit .env with your database credentials

# Push database schema
pnpm db:push

# Start development server
pnpm dev
```

The app will be available at `http://localhost:3000`

## 🎮 Features Implemented

### Host Interface
- ✅ **Game Setup Panel**: Configure rounds, winning patterns, and PDF generation
- ✅ **Play Screen**: 80/20 layout with main image display and played images shelf
- ✅ **Gallery Management**: Full CRUD with Recently Deleted (30-day timer)
- ✅ **Review Mode**: Click played images to review them in main area
- ✅ **End Round Flow**: Confirmation dialogs with "End Game" or "New Round" options
- ✅ **BINGO Verification**: Card ID input dialog for winner verification
- ✅ **Settings Panel**: Unsplash API configuration

### Game Logic
- ✅ 5x5 bingo card generation with FREE center
- ✅ Random image selection (no duplicates per card)
- ✅ Card ID generator (5-character alphanumeric)
- ✅ Pattern detection algorithms (lines, diagonals, corners, X, blackout)
- ✅ Bingo verification against played images

### Backend (Partially Implemented)
- ✅ tRPC procedures structure
- ✅ Database schema design
- ⚠️ State management needs completion
- ⚠️ PDF generation needs implementation
- ⚠️ Unsplash API integration needs API key

## 📁 Project Structure

```
holiday-bingo-export/
├── client/
│   ├── public/
│   │   └── images/          # 40 sample holiday images
│   ├── src/
│   │   ├── components/      # Reusable UI components
│   │   │   ├── GalleryPanel.tsx
│   │   │   ├── GameSetupPanel.tsx
│   │   │   ├── SettingsPanel.tsx
│   │   │   └── BingoVerificationDialog.tsx
│   │   ├── pages/
│   │   │   ├── Home.tsx
│   │   │   └── PlayScreen.tsx
│   │   ├── lib/
│   │   │   └── trpc.ts      # tRPC client
│   │   └── App.tsx
├── server/
│   ├── routers.ts           # tRPC procedures
│   ├── db.ts                # Database helpers
│   └── _core/               # Framework internals
├── drizzle/
│   └── schema.ts            # Database schema
├── shared/
│   └── imageGallery.ts      # Image metadata
└── package.json
```

## 🐛 Known Issues

1. **Played Images Shelf**: Currently shows (0) - requires backend state management completion
2. **PDF Generation**: Not yet implemented - needs library selection and template design
3. **Unsplash Integration**: Requires API key to be added via Settings panel
4. **Pattern Verification**: Backend logic needs connection to card generation system

## 🔧 Development Tasks

See `todo.md` for complete list of remaining tasks.

### High Priority
- Fix played images state management
- Implement tRPC procedures for game state
- Complete PDF generation module
- Add pattern verification backend

### Medium Priority
- Integrate Unsplash API
- Implement card-to-image mapping storage
- Add comprehensive error handling
- Write unit tests for game logic

## 🎨 UI Components

### PlayScreen
- Main game interface with 80/20 layout
- Played images shelf with adjustable icon size
- Pause/Resume functionality
- Review mode for played images
- End Round with confirmation flow

### GalleryPanel
- Grid display of all images
- Single and multi-select modes
- Delete to Recently Deleted
- 30-day timer with restore/permanent delete
- Select All functionality

### GameSetupPanel
- Total rounds configuration
- Wins per round setting
- Visual pattern selector with icons
- Multi-select pattern support
- PDF generation parameters

### SettingsPanel
- Unsplash API key input
- Search tags configuration
- Gallery status display
- Refresh gallery button

## 📝 Environment Variables

Create a `.env` file with these variables:

```env
# Database
DATABASE_URL=mysql://user:password@localhost:3306/holiday_bingo

# JWT Secret (generate a random string)
JWT_SECRET=your-secret-key-here

# Manus OAuth (if using Manus platform)
VITE_APP_ID=your-app-id
OAUTH_SERVER_URL=https://api.manus.im
VITE_OAUTH_PORTAL_URL=https://portal.manus.im

# App Configuration
VITE_APP_TITLE=Holiday Image Bingo
VITE_APP_LOGO=/logo.png

# Optional: Unsplash API (add via Settings panel in UI)
# UNSPLASH_API_KEY=your-unsplash-key
```

## 🧪 Testing

```bash
# Run tests
pnpm test

# Run tests in watch mode
pnpm test:watch

# Type check
pnpm typecheck
```

## 📦 Building for Production

```bash
# Build for production
pnpm build

# Preview production build
pnpm preview
```

## 🤝 Contributing

This is a reference implementation for the Windows native Wails application. See `.ai-orchestration/PROMPT-FOR-CLAUDE.txt` for instructions on building the Go backend modules with Claude Code.

## 📄 License

Proprietary - Internal use only

## 🆘 Support

For issues or questions, refer to the main project documentation or contact the development team.
