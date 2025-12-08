# Secrets Setup Guide - Holiday Bingo

**Date:** 2025-12-08 18:13 UTC  
**Purpose:** Add Unsplash API key securely to enable real image fetching

---

## 🔐 HOW TO ADD YOUR API KEY

### Method 1: Via Settings UI (SAFEST - Recommended)

**After app launches:**
1. Click "Settings" button
2. Enter your Unsplash API key in the password field
3. Click "Save"
4. Key is automatically encrypted with Windows DPAPI
5. Stored at: `%APPDATA%\HolidayBingo\settings.json` (encrypted)

---

### Method 2: Via Environment Variable (For Development)

```powershell
# Set for current PowerShell session only
$env:UNSPLASH_API_KEY = "your-key-here"

# Or set permanently for your user account
[System.Environment]::SetEnvironmentVariable('UNSPLASH_API_KEY', 'your-key-here', 'User')
```

Then modify `LoadSettings()` to check environment variable first:

```go
func (a *App) LoadSettings() (map[string]string, error) {
    // Try environment variable first (for dev)
    if envKey := os.Getenv("UNSPLASH_API_KEY"); envKey != "" {
        a.unsplash = unsplash.NewClient(envKey)
        return map[string]string{
            "unsplashKey": envKey,
            "searchTags":  "winter, holiday, festive",
        }, nil
    }
    
    // Fall back to encrypted file
    settingsFile := filepath.Join(os.Getenv("APPDATA"), "HolidayBingo", "settings.json")
    // ... rest of existing code
}
```

---

### Method 3: Temporary Test File (Quick & Dirty)

**Create:** `C:\Users\ginja\Documents\holiday-bin_go\holiday-bingo\secrets.json`

```json
{
    "unsplashKey": "YOUR_API_KEY_HERE",
    "searchTags": "winter, holiday, festive, snow, christmas"
}
```

**Add to app.go startup:**

```go
func (a *App) startup(ctx context.Context) {
    a.ctx = ctx
    
    // Load secrets for testing
    secretsFile := "secrets.json"
    if data, err := os.ReadFile(secretsFile); err == nil {
        var secrets map[string]string
        if err := json.Unmarshal(data, &secrets); err == nil {
            if key, ok := secrets["unsplashKey"]; ok && key != "" {
                a.unsplash = unsplash.NewClient(key)
                fmt.Println("✅ Unsplash API key loaded from secrets.json")
            }
        }
    }
}
```

**Add to .gitignore:**
```
secrets.json
*.key
```

---

## 🎯 RECOMMENDED APPROACH FOR YOUR USE CASE

**Use Method 3 (Temporary Test File) for fastest testing:**

1. I'll create a secrets.json loader
2. You paste your key in the file
3. App loads it on startup
4. We test with real images
5. Once working, we switch to Method 1 (UI)

---

## 📋 IMPLEMENTATION STEPS

### Step 1: Add Secrets Loader to app.go

```go
// Add to startup() method
func (a *App) startup(ctx context.Context) {
    a.ctx = ctx
    
    // Try to load from secrets.json for development
    a.loadSecretsFile()
}

// Add new method
func (a *App) loadSecretsFile() {
    secretsPath := "secrets.json"
    data, err := os.ReadFile(secretsPath)
    if err != nil {
        // No secrets file, that's okay
        return
    }
    
    var secrets map[string]string
    if err := json.Unmarshal(data, &secrets); err != nil {
        fmt.Printf("Warning: Failed to parse secrets.json: %v\n", err)
        return
    }
    
    if key, ok := secrets["unsplashKey"]; ok && key != "" {
        a.unsplash = unsplash.NewClient(key)
        fmt.Println("✅ Unsplash API key loaded from secrets.json")
    }
    
    fmt.Println("🔑 Ready to fetch real images from Unsplash!")
}
```

### Step 2: Add Real Image Fetching

```go
// Add new method to fetch images
func (a *App) FetchWinterImages(count int) ([]string, error) {
    if a.unsplash == nil {
        return nil, fmt.Errorf("Unsplash client not initialized - add API key")
    }
    
    ctx := context.Background()
    
    // Search for winter holiday images
    query := "winter holiday festive snow christmas"
    photos, err := a.unsplash.Search(ctx, query, count)
    if err != nil {
        return nil, fmt.Errorf("failed to search images: %w", err)
    }
    
    imageURLs := make([]string, len(photos))
    for i, photo := range photos {
        imageURLs[i] = photo.URLs.Regular // Use 1080px wide images
    }
    
    return imageURLs, nil
}
```

### Step 3: Update StartGame to use real images

```go
func (a *App) StartGame(images []string) error {
    // If no images provided, fetch from Unsplash
    if len(images) == 0 && a.unsplash != nil {
        fetchedImages, err := a.FetchWinterImages(30)
        if err != nil {
            fmt.Printf("Warning: Failed to fetch images: %v\n", err)
            // Fall back to dummy images
        } else {
            images = fetchedImages
            fmt.Printf("✅ Fetched %d real images from Unsplash\n", len(images))
        }
    }
    
    // If still no images, use dummy ones
    if len(images) == 0 {
        images = []string{
            "https://images.unsplash.com/photo-1512389142860-9c449e58a543?w=400",
            "https://images.unsplash.com/photo-1543589077-47d81606c1bf?w=400",
            "https://images.unsplash.com/photo-1544551763-46a013bb70d5?w=400",
        }
    }
    
    // ... rest of existing code
}
```

### Step 4: Update GeneratePDFs to use real images

```go
func (a *App) GeneratePDFs(games int, players int) error {
    if games < 1 || players < 1 {
        return fmt.Errorf("games and players must be positive integers")
    }

    // Fetch real images from Unsplash
    imageURLs, err := a.FetchWinterImages(30)
    if err != nil {
        return fmt.Errorf("failed to fetch images: %w", err)
    }
    
    if len(imageURLs) < 24 {
        return fmt.Errorf("need at least 24 images for bingo cards, found %d", len(imageURLs))
    }
    
    // ... rest of existing code with real imageURLs
}
```

---

## 🎯 WHAT YOU NEED TO DO

**Paste your Unsplash API key here (I'll add it to secrets.json):**

```
Your key: _________________________________
```

**Or tell me to:**
1. ✅ Implement secrets.json loader (I add the code)
2. ✅ You create secrets.json manually with your key
3. ✅ I build the exe
4. ✅ You run it and see REAL images!

---

## 🔒 SECURITY NOTES

- `secrets.json` will be added to `.gitignore`
- Never commit this file to git
- For production, use Settings UI (DPAPI encryption)
- This is just for testing/development

---

**Ready to add your key?** 

**Option A:** Tell me "implement it" and I'll add the code, then you create secrets.json  
**Option B:** Give me the key and I'll create the file for you (but it'll be in chat logs)  
**Option C:** Use environment variable method

**Which option?** 🔑
