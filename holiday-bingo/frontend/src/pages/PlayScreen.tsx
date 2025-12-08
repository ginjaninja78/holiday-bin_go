import { useState, useEffect } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Slider } from "@/components/ui/slider";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Play, Pause, SkipForward, Settings as SettingsIcon, ArrowLeft } from "lucide-react";
import { toast } from "sonner";
import { 
  StartGame, 
  PauseGame, 
  ResumeGame, 
  NextImage, 
  GetGameState,
  GenerateCards,
  GetGalleryImages,
  SetUnsplashKey,
  FetchUnsplashImages
} from "../../wailsjs/go/main/App";

interface GameState {
  status: string;
  currentImage: string | null;
  currentImageIndex: number;
  historyCount: number;
  remainingCount: number;
}

interface PlayScreenProps {
  onNavigate: () => void;
}

export default function PlayScreen({ onNavigate }: PlayScreenProps) {
  const [gameState, setGameState] = useState<GameState>({
    status: "idle",
    currentImage: null,
    currentImageIndex: -1,
    historyCount: 0,
    remainingCount: 200,
  });
  
  const [showSettings, setShowSettings] = useState(false);
  const [showGameSetup, setShowGameSetup] = useState(false);
  const [showGallery, setShowGallery] = useState(false);
  
  // Settings state
  const [intervalMs, setIntervalMs] = useState(5000);
  const [unsplashKey, setUnsplashKey] = useState("");
  
  // Game setup state
  const [cardCount, setCardCount] = useState(1);
  const [isGenerating, setIsGenerating] = useState(false);
  
  // Gallery state
  const [galleryImages, setGalleryImages] = useState<string[]>([]);
  const [isFetching, setIsFetching] = useState(false);

  // Poll game state
  useEffect(() => {
    const interval = setInterval(async () => {
      try {
        const state = await GetGameState();
        setGameState(state);
      } catch (err) {
        console.error("Failed to get game state:", err);
      }
    }, 500);
    
    return () => clearInterval(interval);
  }, []);

  const handleStart = async () => {
    try {
      await StartGame(intervalMs);
      toast.success("Game started!");
    } catch (err) {
      toast.error("Failed to start game: " + err);
    }
  };

  const handlePause = async () => {
    try {
      await PauseGame();
      toast.info("Game paused");
    } catch (err) {
      toast.error("Failed to pause game: " + err);
    }
  };

  const handleResume = async () => {
    try {
      await ResumeGame();
      toast.success("Game resumed!");
    } catch (err) {
      toast.error("Failed to resume game: " + err);
    }
  };

  const handleNext = async () => {
    try {
      await NextImage();
    } catch (err) {
      toast.error("Failed to show next image: " + err);
    }
  };

  const handleSaveSettings = async () => {
    try {
      if (unsplashKey) {
        await SetUnsplashKey(unsplashKey);
        toast.success("Settings saved!");
      }
      setShowSettings(false);
    } catch (err) {
      toast.error("Failed to save settings: " + err);
    }
  };

  const handleGenerateCards = async () => {
    try {
      setIsGenerating(true);
      const pdfPath = await GenerateCards(cardCount);
      toast.success(`Generated ${cardCount} cards! Saved to: ${pdfPath}`);
      setShowGameSetup(false);
    } catch (err) {
      toast.error("Failed to generate cards: " + err);
    } finally {
      setIsGenerating(false);
    }
  };

  const handleLoadGallery = async () => {
    try {
      const images = await GetGalleryImages();
      setGalleryImages(images);
    } catch (err) {
      toast.error("Failed to load gallery: " + err);
    }
  };

  const handleFetchUnsplash = async () => {
    try {
      setIsFetching(true);
      await FetchUnsplashImages(20);
      toast.success("Fetched 20 new images from Unsplash!");
      await handleLoadGallery();
    } catch (err) {
      toast.error("Failed to fetch Unsplash images: " + err);
    } finally {
      setIsFetching(false);
    }
  };

  useEffect(() => {
    if (showGallery) {
      handleLoadGallery();
    }
  }, [showGallery]);

  return (
    <div className="min-h-screen p-6" style={{ background: "linear-gradient(to bottom, #f8fafc, #e2e8f0)" }}>
      {/* Header */}
      <div className="max-w-7xl mx-auto mb-6 flex items-center justify-between">
        <Button 
          variant="ghost" 
          onClick={onNavigate}
          className="flex items-center gap-2"
        >
          <ArrowLeft className="w-4 h-4" />
          Back to Home
        </Button>
        
        <div className="flex gap-2">
          <Button
            variant="outline"
            onClick={() => setShowGameSetup(true)}
          >
            Game Setup
          </Button>
          <Button
            variant="outline"
            onClick={() => setShowGallery(true)}
          >
            Gallery
          </Button>
          <Button
            variant="outline"
            onClick={() => setShowSettings(true)}
          >
            <SettingsIcon className="w-4 h-4 mr-2" />
            Settings
          </Button>
        </div>
      </div>

      {/* Main Content */}
      <div className="max-w-7xl mx-auto grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Game Display - Takes up 2/3 */}
        <div className="lg:col-span-2 bg-white/60 backdrop-blur-sm rounded-2xl p-8 border border-gray-200">
          <div className="aspect-square bg-gray-100 rounded-xl flex items-center justify-center mb-6 overflow-hidden">
            {gameState.currentImage ? (
              <img 
                src={gameState.currentImage} 
                alt="Current" 
                className="w-full h-full object-cover"
              />
            ) : (
              <div className="text-center text-gray-400">
                <div className="text-6xl mb-4">🎯</div>
                <p className="text-xl">Start the game to begin!</p>
              </div>
            )}
          </div>

          {/* Game Controls */}
          <div className="flex justify-center gap-4">
            {gameState.status === "idle" && (
              <Button 
                size="lg" 
                onClick={handleStart}
                className="bg-green-600 hover:bg-green-700"
              >
                <Play className="w-5 h-5 mr-2" />
                Start Game
              </Button>
            )}
            
            {gameState.status === "playing" && (
              <>
                <Button 
                  size="lg" 
                  variant="outline"
                  onClick={handlePause}
                >
                  <Pause className="w-5 h-5 mr-2" />
                  Pause
                </Button>
                <Button 
                  size="lg"
                  onClick={handleNext}
                >
                  <SkipForward className="w-5 h-5 mr-2" />
                  Next
                </Button>
              </>
            )}
            
            {gameState.status === "paused" && (
              <>
                <Button 
                  size="lg" 
                  onClick={handleResume}
                  className="bg-green-600 hover:bg-green-700"
                >
                  <Play className="w-5 h-5 mr-2" />
                  Resume
                </Button>
                <Button 
                  size="lg"
                  onClick={handleNext}
                >
                  <SkipForward className="w-5 h-5 mr-2" />
                  Next
                </Button>
              </>
            )}
          </div>
        </div>

        {/* Stats Panel - Takes up 1/3 */}
        <div className="space-y-4">
          <div className="bg-white/60 backdrop-blur-sm rounded-2xl p-6 border border-gray-200">
            <h3 className="font-semibold mb-4">Game Stats</h3>
            <div className="space-y-3">
              <div>
                <p className="text-sm text-gray-600">Status</p>
                <p className="text-lg font-semibold capitalize">{gameState.status}</p>
              </div>
              <div>
                <p className="text-sm text-gray-600">Images Shown</p>
                <p className="text-lg font-semibold">{gameState.historyCount}</p>
              </div>
              <div>
                <p className="text-sm text-gray-600">Remaining</p>
                <p className="text-lg font-semibold">{gameState.remainingCount}</p>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Settings Dialog */}
      <Dialog open={showSettings} onOpenChange={setShowSettings}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Settings</DialogTitle>
            <DialogDescription>
              Configure game settings and API keys
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            <div>
              <Label htmlFor="interval">Auto-advance Interval (ms)</Label>
              <Input
                id="interval"
                type="number"
                value={intervalMs}
                onChange={(e) => setIntervalMs(Number(e.target.value))}
                min={1000}
                max={60000}
              />
            </div>
            <div>
              <Label htmlFor="unsplash-key">Unsplash API Key</Label>
              <Input
                id="unsplash-key"
                type="password"
                value={unsplashKey}
                onChange={(e) => setUnsplashKey(e.target.value)}
                placeholder="Enter your Unsplash access key"
              />
            </div>
            <Button onClick={handleSaveSettings} className="w-full">
              Save Settings
            </Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* Game Setup Dialog */}
      <Dialog open={showGameSetup} onOpenChange={setShowGameSetup}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Game Setup</DialogTitle>
            <DialogDescription>
              Generate bingo cards for your game
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            <div>
              <Label htmlFor="card-count">Number of Cards</Label>
              <Slider
                id="card-count"
                min={1}
                max={200}
                step={1}
                value={[cardCount]}
                onValueChange={([value]) => setCardCount(value)}
              />
              <p className="text-sm text-gray-600 mt-2">{cardCount} cards</p>
            </div>
            <Button 
              onClick={handleGenerateCards} 
              className="w-full"
              disabled={isGenerating}
            >
              {isGenerating ? "Generating..." : "Generate Cards"}
            </Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* Gallery Dialog */}
      <Dialog open={showGallery} onOpenChange={setShowGallery}>
        <DialogContent className="max-w-4xl max-h-[80vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>Image Gallery ({galleryImages.length} images)</DialogTitle>
            <DialogDescription>
              Manage your image library
            </DialogDescription>
          </DialogHeader>
          <div className="mb-4">
            <Button 
              onClick={handleFetchUnsplash}
              disabled={isFetching}
              className="w-full"
            >
              {isFetching ? "Fetching..." : "Fetch 20 Images from Unsplash"}
            </Button>
          </div>
          <div className="grid grid-cols-4 gap-4">
            {galleryImages.map((img, idx) => (
              <div key={idx} className="aspect-square bg-gray-100 rounded-lg overflow-hidden">
                <img 
                  src={img} 
                  alt={`Gallery ${idx + 1}`} 
                  className="w-full h-full object-cover"
                />
              </div>
            ))}
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}
