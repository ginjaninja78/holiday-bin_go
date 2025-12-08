import { useState, useEffect } from 'react';
import { Sheet, SheetContent, SheetHeader, SheetTitle } from './ui/sheet';
import { Input } from './ui/input';
import { Label } from './ui/label';
import { Button } from './ui/button';
import { GeneratePDFs, StartGame, GetGalleryInfo } from '../../wailsjs/go/main/App';
import { EventsOn } from '../../wailsjs/runtime/runtime';

/**
 * Props for GameSetupPanel component
 */
interface GameSetupPanelProps {
  /** Whether the setup panel is visible */
  open: boolean;
  /** Callback function when panel is closed */
  onClose: () => void;
}

/**
 * Available winning patterns for bingo games.
 * Each pattern has a unique ID, display name, and ASCII art icon.
 * 
 * Pattern Types:
 * - row: Any horizontal line (5 in a row)
 * - column: Any vertical line (5 in a column)
 * - diagonal: Either diagonal line
 * - four-corners: All 4 corner squares
 * - full-card: All 25 squares (blackout)
 */
const PATTERNS = [
  { id: 'row', name: 'Any Row', icon: '━━━━━' },
  { id: 'column', name: 'Any Column', icon: '┃' },
  { id: 'diagonal', name: 'Diagonal', icon: '╲╱' },
  { id: 'four-corners', name: 'Four Corners', icon: '┌┐└┘' },
  { id: 'full-card', name: 'Full Card', icon: '█' },
];

/**
 * GameSetupPanel Component
 * 
 * Right-side drawer for game configuration and card generation:
 * - Number of games (1-20)
 * - Players per game (1-500)
 * - Winning pattern selection (multi-select)
 * - PDF card generation with progress tracking
 * - Quick game start
 * 
 * Features:
 * - Real-time calculation of total cards (games × players)
 * - Event-driven PDF generation progress
 * - Visual pattern selector with ASCII art icons
 * - Multi-select pattern support
 * 
 * Backend Integration:
 * - GeneratePDFs(): Create printable cards
 * - StartGame(): Initialize game with image list
 * - Event listeners: pdf:progress, pdf:complete
 * 
 * State Management:
 * - Local UI state for configuration
 * - Event-driven progress updates
 * - Blocking UI during PDF generation
 * 
 * @component
 * @param {GameSetupPanelProps} props - Component props
 * @example
 * ```tsx
 * <GameSetupPanel 
 *   open={isOpen} 
 *   onClose={() => setIsOpen(false)} 
 * />
 * ```
 */
export function GameSetupPanel({ open, onClose }: GameSetupPanelProps) {
  // Number of different bingo games to create (1-20)
  const [games, setGames] = useState(1);
  
  // Number of players per game (1-500)
  const [players, setPlayers] = useState(10);
  
  // Selected winning patterns (multi-select)
  const [selectedPatterns, setSelectedPatterns] = useState<string[]>(['row']);
  
  // PDF generation state
  const [generating, setGenerating] = useState(false);
  const [progress, setProgress] = useState(0);
  const [total, setTotal] = useState(0);
  
  // Gallery state
  const [galleryInfo, setGalleryInfo] = useState<any>(null);

  /**
   * Load gallery info when panel opens
   */
  useEffect(() => {
    if (open) {
      loadGalleryInfo();
    }
  }, [open]);

  /**
   * Set up event listeners for PDF generation progress.
   * These events are emitted by the Go backend during GeneratePDFs().
   * 
   * Events:
   * - pdf:progress: {current: number, total: number}
   * - pdf:complete: {count: number}
   */
  useEffect(() => {
    // Listen for progress updates during PDF generation
    EventsOn('pdf:progress', (data: any) => {
      setProgress(data.current);
      setTotal(data.total);
    });

    // Listen for completion event
    EventsOn('pdf:complete', () => {
      setGenerating(false);
      setProgress(0);
      setTotal(0);
      alert('PDFs generated successfully!');
    });
  }, []);

  const loadGalleryInfo = async () => {
    try {
      const info = await GetGalleryInfo();
      setGalleryInfo(info);
    } catch (err) {
      console.error('Failed to load gallery info:', err);
    }
  };

  /**
   * Initiates PDF card generation with current configuration.
   * Progress is tracked via backend events (pdf:progress, pdf:complete).
   * 
   * Total cards = games × players
   * Example: 5 games × 20 players = 100 unique cards
   * 
   * @async
   * @throws {Error} If validation fails or generation fails
   */
  const handleGenerate = async () => {
    setGenerating(true);
    try {
      await GeneratePDFs(games, players);
    } catch (err: any) {
      alert('Error generating PDFs: ' + err);
      setGenerating(false);
    }
  };

  /**
   * Toggles a winning pattern in the selection.
   * Multiple patterns can be selected simultaneously.
   * 
   * @param {string} patternId - ID of pattern to toggle (e.g., 'row', 'diagonal')
   */
  const togglePattern = (patternId: string) => {
    setSelectedPatterns(prev =>
      prev.includes(patternId)
        ? prev.filter(p => p !== patternId)
        : [...prev, patternId]
    );
  };

  /**
   * Initializes a new game session with images from gallery.
   * 
   * @async
   * @throws {Error} If StartGame validation fails or gallery is empty
   */
  const handleStartGame = async () => {
    if (!galleryInfo || galleryInfo.total < 24) {
      alert(`Need at least 24 images in gallery. Current: ${galleryInfo?.total || 0}. Please fetch images from Settings.`);
      return;
    }
    
    // Use placeholder URLs - backend will load from gallery
    // TODO: Backend should provide GetGalleryImages() method
    const images = Array.from({ length: Math.min(24, galleryInfo.total) }, (_, i) => 
      `gallery-image-${i}`
    );
    
    try {
      await StartGame(images);
      onClose();
    } catch (err: any) {
      alert('Error starting game: ' + err);
    }
  };

  // Calculate progress percentage for display
  const progressPercent = total > 0 ? Math.round((progress / total) * 100) : 0;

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
              className="mt-1"
            />
            <p className="text-xs text-gray-500 mt-1">
              How many different games to create
            </p>
          </div>
          
          <div>
            <Label>Number of Players per Game</Label>
            <Input
              type="number"
              min="1"
              max="500"
              value={players}
              onChange={(e) => setPlayers(Number(e.target.value))}
              className="mt-1"
            />
            <p className="text-xs text-gray-500 mt-1">
              Total cards: {games * players}
            </p>
          </div>
          
          <div>
            <Label className="mb-2 block">Winning Patterns</Label>
            <div className="grid grid-cols-2 gap-2">
              {PATTERNS.map(pattern => (
                <button
                  key={pattern.id}
                  className={`p-3 border rounded text-center transition-colors ${
                    selectedPatterns.includes(pattern.id)
                      ? 'bg-blue-500 text-white border-blue-600'
                      : 'bg-white hover:bg-gray-50 border-gray-300'
                  }`}
                  onClick={() => togglePattern(pattern.id)}
                >
                  <div className="text-2xl font-mono mb-1">{pattern.icon}</div>
                  <div className="text-xs">{pattern.name}</div>
                </button>
              ))}
            </div>
          </div>
          
          {galleryInfo && (
            <div className="p-3 bg-slate-100 rounded text-sm">
              <div className="font-semibold mb-1">Gallery Status</div>
              <div className="text-xs text-gray-600">
                Images: {galleryInfo.total} (minimum 24 needed)
              </div>
            </div>
          )}
          
          <div className="space-y-2">
            <Button
              onClick={handleGenerate}
              disabled={generating || !galleryInfo || galleryInfo.total < 24}
              className="w-full"
            >
              {generating ? `Generating... ${progressPercent}%` : 'Generate PDFs'}
            </Button>

            <Button
              onClick={handleStartGame}
              variant="secondary"
              className="w-full"
              disabled={!galleryInfo || galleryInfo.total < 24}
            >
              Start Game
            </Button>
            
            {(!galleryInfo || galleryInfo.total < 24) && (
              <p className="text-xs text-orange-600 text-center">
                ⚠️ Fetch images from Settings first
              </p>
            )}
          </div>
        </div>
      </SheetContent>
    </Sheet>
  );
}
