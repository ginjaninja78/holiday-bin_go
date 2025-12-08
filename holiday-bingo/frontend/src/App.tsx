import { useState } from 'react';
import { HomePage } from './pages/HomePage';
import { GameDisplay } from './components/GameDisplay';
import { SettingsPanel } from './components/SettingsPanel';
import { GameSetupPanel } from './components/GameSetupPanel';
import { Button } from './components/ui/button';

/**
 * Holiday Bingo Application - Main Component
 * 
 * Root component that orchestrates the entire application:
 * - HomePage: Landing page with "Host a Game" button
 * - Host Dashboard: Header with navigation + GameDisplay
 * - Settings drawer (right-side panel)
 * - Game setup drawer (right-side panel)
 * 
 * Architecture:
 * - Single-page application with simple routing
 * - State management at root level for page and drawer visibility
 * - Child components handle their own feature state
 * 
 * Pages:
 * - home: Landing page with CTA button
 * - host: Full host dashboard with game controls
 * 
 * @component
 */
function App() {
  // Current page: 'home' or 'host'
  const [currentPage, setCurrentPage] = useState<'home' | 'host'>('home');
  
  // Settings panel visibility state
  const [settingsOpen, setSettingsOpen] = useState(false);
  
  // Game setup panel visibility state
  const [setupOpen, setSetupOpen] = useState(false);

  // Show HomePage with "Go to Host Dashboard" button
  if (currentPage === 'home') {
    return (
      <>
        <HomePage onHostGame={() => setCurrentPage('host')} />
        <SettingsPanel open={settingsOpen} onClose={() => setSettingsOpen(false)} />
      </>
    );
  }

  // Show Host Dashboard with game controls
  return (
    <div className="h-screen flex flex-col">
      {/* Header */}
      <header className="bg-slate-800 text-white p-4 flex justify-between items-center shadow-md">
        <div className="flex items-center gap-3">
          <Button
            onClick={() => setCurrentPage('home')}
            variant="ghost"
            size="sm"
            className="text-white hover:bg-slate-700"
          >
            ← Back
          </Button>
          <div className="text-3xl">🎄</div>
          <h1 className="text-2xl font-bold">Holiday Bingo - Host Dashboard</h1>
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
