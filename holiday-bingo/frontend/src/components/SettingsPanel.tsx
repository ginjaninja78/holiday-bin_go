import { useState, useEffect } from 'react';
import { Sheet, SheetContent, SheetHeader, SheetTitle } from './ui/sheet';
import { Input } from './ui/input';
import { Label } from './ui/label';
import { Button } from './ui/button';
import { SaveSettings, LoadSettings, GetGalleryInfo, FetchWinterImages } from '../../wailsjs/go/main/App';

/**
 * Props for SettingsPanel component
 */
interface SettingsPanelProps {
  /** Whether the settings panel is visible */
  open: boolean;
  /** Callback function when panel is closed */
  onClose: () => void;
}

/**
 * SettingsPanel Component
 * 
 * Right-side drawer for application configuration:
 * - Unsplash API key (for image fetching)
 * - Search tags (comma-separated keywords)
 * 
 * Features:
 * - Auto-loads settings on panel open
 * - Password-masked API key input
 * - Helpful links to Unsplash developer portal
 * - Settings persistence via Go backend
 * 
 * Backend Integration:
 * - LoadSettings(): Retrieve saved settings on open
 * - SaveSettings(): Persist changes to disk
 * 
 * State Management:
 * - Settings are loaded fresh each time panel opens
 * - Changes are only persisted when Save is clicked
 * - Closing without saving discards changes
 * 
 * @component
 * @param {SettingsPanelProps} props - Component props
 * @example
 * ```tsx
 * <SettingsPanel 
 *   open={isOpen} 
 *   onClose={() => setIsOpen(false)} 
 * />
 * ```
 */
export function SettingsPanel({ open, onClose }: SettingsPanelProps) {
  // Unsplash API access key (stored encrypted in production)
  const [unsplashKey, setUnsplashKey] = useState('');
  
  // Comma-separated search tags for image queries
  const [searchTags, setSearchTags] = useState('winter, holiday, festive');
  
  // Gallery state
  const [galleryInfo, setGalleryInfo] = useState<any>(null);
  const [fetchMessage, setFetchMessage] = useState('');

  /**
   * Load settings from backend when panel opens.
   * This ensures we always have the latest saved values.
   */
  useEffect(() => {
    if (open) {
      loadSettings();
      loadGalleryInfo();
    }
  }, [open]);

  /**
   * Retrieves current settings from Go backend.
   * Falls back to default values if loading fails.
   * 
   * @async
   * @throws {Error} If backend communication fails (caught and logged)
   */
  const loadSettings = async () => {
    try {
      const settings = await LoadSettings();
      setUnsplashKey(settings.unsplashKey || '');
      setSearchTags(settings.searchTags || 'winter, holiday, festive');
    } catch (err) {
      console.error('Failed to load settings:', err);
    }
  };

  /**
   * Load gallery information from backend
   */
  const loadGalleryInfo = async () => {
    try {
      const info = await GetGalleryInfo();
      setGalleryInfo(info);
    } catch (err) {
      console.error('Failed to load gallery info:', err);
    }
  };

  /**
   * Fetch winter images from Unsplash
   */
  const handleFetchImages = async (count: number) => {
    try {
      setFetchMessage('Fetching images...');
      const message = await FetchWinterImages(count);
      setFetchMessage(message);
      await loadGalleryInfo(); // Refresh gallery info
    } catch (err: any) {
      setFetchMessage('Error: ' + err);
    }
  };

  /**
   * Persists current settings to backend and closes panel.
   * Settings are validated and saved to disk (encrypted for API keys).
   * 
   * @async
   * @throws {Error} If validation fails or backend save fails
   */
  const handleSave = async () => {
    try {
      await SaveSettings(unsplashKey, searchTags);
      await loadGalleryInfo(); // Refresh after saving (API key might have changed)
      alert('Settings saved successfully!');
    } catch (err: any) {
      alert('Error saving settings: ' + err);
    }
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
              className="mt-1"
            />
            <p className="text-xs text-gray-500 mt-1">
              Get your API key from <a href="https://unsplash.com/developers" target="_blank" rel="noreferrer" className="underline">Unsplash Developers</a>
            </p>
          </div>
          
          <div>
            <Label htmlFor="search-tags">Search Tags</Label>
            <Input
              id="search-tags"
              value={searchTags}
              onChange={(e) => setSearchTags(e.target.value)}
              placeholder="winter, holiday, festive"
              className="mt-1"
            />
            <p className="text-xs text-gray-500 mt-1">
              Comma-separated tags for image search
            </p>
          </div>
          
          <Button onClick={handleSave} className="w-full">
            Save Settings
          </Button>
          
          <div className="border-t pt-4 mt-4">
            <Label className="text-lg font-semibold">Image Gallery</Label>
            {galleryInfo && (
              <div className="mt-2 space-y-2 text-sm">
                <div className="flex justify-between">
                  <span className="text-gray-600">Total Images:</span>
                  <span className="font-semibold">{galleryInfo.total}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-gray-600">API Key:</span>
                  <span className="font-semibold">{galleryInfo.hasApiKey ? '✅ Configured' : '❌ Not Set'}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-gray-600">Requests This Hour:</span>
                  <span className="font-semibold">{galleryInfo.requestsThisHour}/50</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-gray-600">Reset In:</span>
                  <span className="font-semibold">{galleryInfo.minutesUntilReset} min</span>
                </div>
              </div>
            )}
            
            <div className="mt-4 space-y-2">
              <Button 
                onClick={() => handleFetchImages(10)} 
                variant="secondary"
                className="w-full"
                disabled={!galleryInfo?.hasApiKey}
              >
                Fetch 10 Images
              </Button>
              <Button 
                onClick={() => handleFetchImages(25)} 
                variant="secondary"
                className="w-full"
                disabled={!galleryInfo?.hasApiKey}
              >
                Fetch 25 Images (Recommended)
              </Button>
            </div>
            
            {fetchMessage && (
              <div className="mt-2 p-2 bg-slate-100 rounded text-xs whitespace-pre-wrap">
                {fetchMessage}
              </div>
            )}
          </div>
        </div>
      </SheetContent>
    </Sheet>
  );
}
