# How to Add Your Unsplash API Key

## Quick Start (30 seconds)

1. **Copy the template:**
   ```
   copy secrets.json.template secrets.json
   ```

2. **Edit secrets.json and paste your API key:**
   ```json
   {
     "unsplashKey": "YOUR_API_KEY_HERE",
     "searchTags": "winter, holiday, festive, snow, christmas"
   }
   ```

3. **Run the app - it will automatically load your key!**

## What Happens:
- App looks for `secrets.json` on startup
- If found, loads your API key
- Fetches 30 real winter holiday images from Unsplash
- Creates unique bingo cards with actual photos!

## Console Output:
```
✅ Unsplash API key loaded from secrets.json
🔑 Ready to fetch real winter holiday images!
🔍 Fetching real winter holiday images from Unsplash...
  📷 1: winter scene by abc123
  📷 2: holiday lights by def456
  ...
✅ Fetched 30 real images from Unsplash
```

## Security:
- `secrets.json` is in `.gitignore` - won't be committed
- For production, use Settings UI (DPAPI encryption)
- This method is for quick testing only

## Need an API Key?
https://unsplash.com/developers
(Free tier: 50 requests/hour)

