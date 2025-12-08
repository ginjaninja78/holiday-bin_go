import { useState } from 'react';
import { GameDisplay } from './components/GameDisplay';
import { SettingsPanel } from './components/SettingsPanel';
import { GameSetupPanel } from './components/GameSetupPanel';
import { Button } from './components/ui/button';

/**
 * Holiday Bingo Application - Main Component
 * 
 * Root component that orchestrates the entire application:
 * - Header with navigation buttons
 * - Main game display area
 * - Settings drawer (right-side panel)
 * - Game setup drawer (right-side panel)
 * 
 * Architecture:
 * - Single-page application with drawer navigation
 * - State management at root level for drawer visibility
 * - Child components handle their own feature state
 * 
 * Layout Structure:
 * ┌─────────────────────────────────────┐
 * │ Header (Settings, Game Setup btns) │
 * ├─────────────────────────────────────┤
 * │                                     │
 * │         GameDisplay                 │
 * │       (Main Content)                │
 * │                                     │
 * └─────────────────────────────────────┘
 * 
 * Drawer Pattern:
 * - Only one drawer open at a time
 * - Drawers slide in from right
 * - Click outside or close button to dismiss
 * 
 * @component
 */
function App() {
  // Settings panel visibility state
  const [settingsOpen, setSettingsOpen] = useState(false);
  
  // Game setup panel visibility state
  const [setupOpen, setSetupOpen] = useState(false);

  return (
    <div className="h-screen flex flex-col">
      {/* Header */}
      <header className="bg-slate-800 text-white p-4 flex justify-between items-center shadow-md">
        <div className="flex items-center gap-3">
          <div className="text-3xl">🎄</div>
          <h1 className="text-2xl font-bold">Holiday Bingo</h1>
        </div>
        <div className="flex gap-2">
          <Button 
            onClick={() => setSetupOpen(true)} 
            variant="secondary"
            size="sm"
          >
            Game Setup
          </Button>
          <Button 
            onClick={() => setSettingsOpen(true)}
            variant="secondary"
            size="sm"
          >
            Settings
          </Button>
        </div>
      </header>

      {/* Main Content */}
      <main className="flex-1 overflow-hidden">
        <GameDisplay />
      </main>

      {/* Drawers */}
      <SettingsPanel open={settingsOpen} onClose={() => setSettingsOpen(false)} />
      <GameSetupPanel open={setupOpen} onClose={() => setSetupOpen(false)} />
    </div>
  );
}

export default App
