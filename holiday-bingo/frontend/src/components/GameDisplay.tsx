import { useState, useEffect } from 'react';
import { NextImage, PauseGame, ResumeGame, GetGameState } from '../../wailsjs/go/main/App';
import { Button } from './ui/button';
import { main } from '../../wailsjs/go/models';

/**
 * GameDisplay Component
 * 
 * Main game interface with 80/20 layout:
 * - Top 20%: Horizontal scrollable shelf of played images
 * - Bottom 80%: Large display area for current image
 * 
 * Features:
 * - Adjustable icon size (40-120px) for played images shelf
 * - Click any played image to review it in main display
 * - Next/Pause/Resume controls
 * - Real-time game state synchronization with Go backend
 * - Automatic state refresh on component mount
 * 
 * State Management:
 * - gameState: Synced with Go backend via Wails bindings
 * - iconSize: Local UI preference (not persisted)
 * 
 * Backend Communication:
 * - NextImage(): Advance to next image
 * - PauseGame(): Pause game session
 * - ResumeGame(): Resume paused game
 * - GetGameState(): Refresh current state
 * 
 * @component
 * @example
 * ```tsx
 * <GameDisplay />
 * ```
 */
export function GameDisplay() {
  // Game state synchronized with Go backend
  const [gameState, setGameState] = useState<main.GameState>({
    currentImage: '',
    playedImages: [],
    remainingCount: 0,
    isPaused: false,
    isRunning: false,
  });
  
  // UI preference for played images icon size (40-120px)
  const [iconSize, setIconSize] = useState(80);

  /**
   * Loads current game state from Go backend.
   * Called on component mount and after pause/resume actions.
   * 
   * @async
   * @throws {Error} If backend communication fails
   */
  const loadGameState = async () => {
    try {
      const state = await GetGameState();
      setGameState(state);
    } catch (err) {
      console.error('Failed to load game state:', err);
    }
  };

  // Load initial game state on component mount
  useEffect(() => {
    loadGameState();
  }, []);

  /**
   * Advances to the next image in the game sequence.
   * Backend handles moving current image to history and popping next from queue.
   * 
   * @async
   * @throws {Error} If game is not running or is paused
   */
  const handleNext = async () => {
    try {
      const state = await NextImage();
      setGameState(state);
    } catch (err: any) {
      alert('Error: ' + err);
    }
  };

  /**
   * Pauses the current game session.
   * Current image remains displayed, state is preserved.
   * 
   * @async
   * @throws {Error} If no game is running
   */
  const handlePause = async () => {
    try {
      await PauseGame();
      loadGameState();
    } catch (err: any) {
      alert('Error: ' + err);
    }
  };

  /**
   * Resumes a paused game session.
   * Enables NextImage functionality again.
   * 
   * @async
   * @throws {Error} If no game is running or game is not paused
   */
  const handleResume = async () => {
    try {
      await ResumeGame();
      loadGameState();
    } catch (err: any) {
      alert('Error: ' + err);
    }
  };

  /**
   * Displays a previously played image in the main view.
   * This is a local operation (doesn't affect backend state).
   * 
   * @param {string} image - URL or path of image to review
   */
  const handleReview = (image: string) => {
    setGameState(prev => ({ ...prev, currentImage: image }));
  };

  // Show empty state if no game is active
  if (!gameState.isRunning) {
    return (
      <div className="flex flex-col h-full items-center justify-center p-8">
        <div className="text-center">
          <h2 className="text-2xl font-bold mb-4">No Game Running</h2>
          <p className="text-gray-600">Start a game from the Game Setup panel</p>
        </div>
      </div>
    );
  }

  return (
    <div className="flex flex-col h-full">
      {/* Played Images Shelf (20%) */}
      <div className="h-[20%] border-b bg-slate-100 p-4 overflow-hidden">
        <div className="flex items-center gap-2 mb-2">
          <span className="text-sm font-medium">Played Images: {gameState.playedImages?.length || 0}</span>
          <span className="text-sm text-gray-500">Remaining: {gameState.remainingCount}</span>
          <div className="ml-auto flex items-center gap-2">
            <span className="text-xs text-gray-500">{iconSize}px</span>
            <input
              type="range"
              min="40"
              max="120"
              value={iconSize}
              onChange={(e) => setIconSize(Number(e.target.value))}
              className="w-32"
            />
          </div>
        </div>
        <div className="flex gap-2 overflow-x-auto h-[calc(100%-2rem)]">
          {gameState.playedImages?.map((img, idx) => (
            <img
              key={idx}
              src={img}
              alt={`Played ${idx + 1}`}
              className="cursor-pointer hover:ring-2 hover:ring-blue-500 rounded object-cover flex-shrink-0"
              style={{ width: iconSize, height: iconSize }}
              onClick={() => handleReview(img)}
            />
          ))}
        </div>
      </div>

      {/* Main Display Area (80%) */}
      <div className="h-[80%] flex flex-col items-center justify-center p-8 bg-gradient-to-br from-slate-50 to-blue-50">
        {gameState.currentImage ? (
          <img
            src={gameState.currentImage}
            alt="Current"
            className="max-w-full max-h-full object-contain rounded-lg shadow-2xl"
          />
        ) : (
          <div className="text-gray-400 text-xl">Press "Next Image" to start</div>
        )}
        
        <div className="mt-8 flex gap-4">
          {!gameState.isPaused ? (
            <>
              <Button 
                onClick={handleNext} 
                size="lg"
                disabled={gameState.remainingCount === 0}
              >
                Next Image
              </Button>
              <Button 
                onClick={handlePause} 
                variant="secondary"
                size="lg"
              >
                Pause
              </Button>
            </>
          ) : (
            <Button 
              onClick={handleResume} 
              size="lg"
            >
              Resume
            </Button>
          )}
        </div>
      </div>
    </div>
  );
}
