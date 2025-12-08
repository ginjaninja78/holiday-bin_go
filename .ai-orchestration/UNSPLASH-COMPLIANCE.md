# Unsplash API Compliance - CRITICAL REQUIREMENTS

**Date:** 2025-12-08 18:17 UTC  
**Status:** MUST IMPLEMENT BEFORE RELEASE

---

## 🚨 STRICT API RATE LIMITS

### **Demo/Testing Tier:**
- **50 requests per hour** (NOT per minute!)
- Resets every hour on the hour
- Exceeding = API blocked for remainder of hour

### **Production Tier (requires application):**
- 5,000 requests per hour
- Must apply at: https://unsplash.com/oauth/applications

---

## 📊 OUR USE CASE - 200 IMAGE GALLERY

### **Problem:**
- Need 200 unique winter holiday images
- Demo tier: 50 requests/hour
- Solution: **Batch fetching with rate limiting**

### **Strategy:**

```
Session 1 (Hour 1): Fetch 50 images → Wait 1 hour
Session 2 (Hour 2): Fetch 50 images → Wait 1 hour  
Session 3 (Hour 3): Fetch 50 images → Wait 1 hour
Session 4 (Hour 4): Fetch 50 images → COMPLETE (200 total)
```

**Total Time:** ~4 hours to fill initial gallery

---

## 🖼️ IMAGE RESOLUTION REQUIREMENTS

### **Your Template Reference:**
Based on the bingo card template you provided, images must be:

1. **During Game Play (Large Display):**
   - Resolution: **1920x1080 or higher** (Full HD)
   - Unsplash URL: `photo.URLs.Full` (2048px on shortest side)
   - Use case: Center stage display for all players to see

2. **Bingo Card Grid (Small Thumbnails):**
   - Resolution: **400x400 pixels** (square crop)
   - Unsplash URL: `photo.URLs.Small` (400px on shortest side)
   - Use case: 5×5 grid on printable PDF cards

3. **Storage:**
   - Gallery database stores BOTH URLs per image
   - Large URL for gameplay
   - Small URL for PDF generation

---

## 📋 UNSPLASH API GUIDELINES (Mandatory)

### **1. Attribution Requirements**

**MUST display on every image shown:**
```
Photo by [Photographer Name] on Unsplash
```

**Implementation:**
- Game play screen: Overlay photographer name
- PDF cards: Credit section at bottom
- About screen: "Powered by Unsplash" with logo

### **2. UTM Parameters (Required)**

All image URLs MUST include UTM tracking:
```
?utm_source=holiday_bingo&utm_medium=referral
```

Example:
```
https://images.unsplash.com/photo-xxx?utm_source=holiday_bingo&utm_medium=referral
```

### **3. Download Tracking**

**When an image is displayed, MUST trigger download endpoint:**
```
GET https://api.unsplash.com/photos/{id}/download
```

This:
- Counts as credit to photographer
- Required by Unsplash API terms
- Does NOT count against rate limit

### **4. Hotlinking**

✅ **ALLOWED:** Direct linking to Unsplash CDN URLs
❌ **FORBIDDEN:** Downloading and hosting images yourself

Use Unsplash URLs directly in app/PDFs.

---

## 🔧 IMPLEMENTATION REQUIREMENTS

### **Phase 1: Rate-Limited Gallery Refresh**

```go
// pkg/gallery/refresh.go

type GalleryRefresher struct {
    gallery  *Gallery
    unsplash *unsplash.Client
    
    // Rate limiting
    requestsThisHour int
    hourStartTime    time.Time
    maxPerHour       int // 50 for demo, 5000 for production
}

func (r *GalleryRefresher) RefreshGallery(ctx context.Context, targetCount int) error {
    current := r.gallery.Count()
    needed := targetCount - current
    
    if needed <= 0 {
        return nil // Gallery full
    }
    
    // Check rate limit
    if time.Since(r.hourStartTime) > time.Hour {
        r.requestsThisHour = 0
        r.hourStartTime = time.Now()
    }
    
    available := r.maxPerHour - r.requestsThisHour
    if available <= 0 {
        return fmt.Errorf("rate limit reached, %d minutes until reset", 
            60 - int(time.Since(r.hourStartTime).Minutes()))
    }
    
    // Fetch what we can this hour
    toFetch := min(needed, available)
    
    queries := []string{
        "winter snow festive",
        "christmas lights decorations",
        "holiday celebration family",
        "hanukkah menorah",
        "kwanzaa celebration",
    }
    
    for _, query := range queries {
        if toFetch <= 0 {
            break
        }
        
        perPage := min(toFetch / len(queries), 30) // Max 30 per request
        
        photos, err := r.unsplash.SearchPhotos(ctx, query, perPage)
        if err != nil {
            log.Printf("Search failed: %v", err)
            continue
        }
        
        r.requestsThisHour++
        
        for _, photo := range photos {
            // Store BOTH resolutions
            img := &Image{
                Filename:    fmt.Sprintf("%s.jpg", photo.ID),
                URL:         photo.URLs.Full,   // Large: gameplay
                ThumbnailURL: photo.URLs.Small, // Small: PDF cards
                Source:      "unsplash",
                Tags:        []string{query},
                
                // Attribution (REQUIRED)
                Photographer: photo.User.Name,
                PhotographerURL: photo.User.Links.HTML + "?utm_source=holiday_bingo&utm_medium=referral",
                UnsplashID:   photo.ID,
            }
            
            _, err := r.gallery.Add(img)
            if err != nil {
                log.Printf("Failed to add image: %v", err)
            }
            
            toFetch--
            
            // Trigger download endpoint (photographer credit)
            go r.unsplash.TriggerDownload(ctx, photo.ID)
        }
    }
    
    log.Printf("Fetched %d images, %d requests this hour, %d total in gallery", 
        needed - toFetch, r.requestsThisHour, r.gallery.Count())
    
    return nil
}
```

### **Phase 2: Update Image Schema**

```go
// pkg/gallery/image.go

type Image struct {
    ID           int64    `json:"id"`
    Filename     string   `json:"filename"`
    
    // Two resolution URLs
    URL          string   `json:"url"`          // Full res for gameplay
    ThumbnailURL string   `json:"thumbnailUrl"` // 400x400 for PDFs
    
    // Attribution (REQUIRED by Unsplash)
    Photographer    string `json:"photographer"`
    PhotographerURL string `json:"photographerUrl"`
    UnsplashID      string `json:"unsplashId"`
    
    Source       string   `json:"source"`
    Tags         []string `json:"tags"`
    DateAdded    string   `json:"dateAdded"`
}
```

### **Phase 3: Database Migration**

```sql
ALTER TABLE images ADD COLUMN thumbnail_url TEXT;
ALTER TABLE images ADD COLUMN photographer TEXT;
ALTER TABLE images ADD COLUMN photographer_url TEXT;
ALTER TABLE images ADD COLUMN unsplash_id TEXT;
```

### **Phase 4: Attribution Display**

**Game Play Screen (React):**
```tsx
<div className="relative">
  <img src={currentImage.url} alt="Bingo" className="w-full h-auto" />
  
  {/* Attribution overlay */}
  <div className="absolute bottom-0 left-0 right-0 bg-black/70 text-white p-2 text-sm">
    Photo by{' '}
    <a href={currentImage.photographerUrl} target="_blank" className="underline">
      {currentImage.photographer}
    </a>
    {' '}on{' '}
    <a href="https://unsplash.com?utm_source=holiday_bingo&utm_medium=referral" 
       target="_blank" 
       className="underline">
      Unsplash
    </a>
  </div>
</div>
```

**PDF Cards:**
```go
// Add to bottom of each card
pdf.SetFont("Arial", "", 6)
pdf.Text(x, y+cardHeight-2, "Photos by various artists on Unsplash")
```

---

## 🎯 PROGRESSIVE LOADING UI

### **User Experience:**

```
Initial Launch:
┌─────────────────────────────────────┐
│  Welcome to Holiday Bingo!          │
│                                     │
│  🔄 Building your image gallery...  │
│                                     │
│  Progress: 0/200 images             │
│  ├─ Fetching: 50 images             │
│  ├─ Remaining: 150 images           │
│  └─ Next batch: In 53 minutes       │
│                                     │
│  You can play with available images!│
│  [Start Game] [Settings]            │
└─────────────────────────────────────┘
```

**Background refresh:**
- Timer runs in background
- Fetches 50 images every hour
- User can play with partial gallery
- Notification when gallery complete

---

## 📈 RATE LIMIT MONITORING

### **Dashboard Widget:**

```tsx
<Card>
  <CardHeader>
    <CardTitle>Unsplash API Status</CardTitle>
  </CardHeader>
  <CardContent>
    <div className="space-y-2">
      <Progress value={(requestsThisHour / 50) * 100} />
      <p className="text-sm text-muted-foreground">
        {requestsThisHour}/50 requests this hour
      </p>
      <p className="text-xs">
        Resets in: {60 - minutesPassed} minutes
      </p>
    </div>
  </CardContent>
</Card>
```

---

## ⚠️ ERROR HANDLING

### **Rate Limit Exceeded (429):**

```go
if resp.StatusCode == 429 {
    // Get reset time from header
    resetTime := resp.Header.Get("X-Ratelimit-Reset")
    
    return fmt.Errorf("rate limit exceeded, resets at %s", resetTime)
}
```

### **User Message:**

```
⚠️ Rate Limit Reached

We've fetched the maximum 50 images this hour.

Your gallery has 127/200 images.

Next batch available in: 43 minutes

You can still:
✅ Play games with current images
✅ Generate PDF cards
✅ Configure settings
```

---

## 🔐 PRODUCTION CHECKLIST

Before release, MUST implement:

- [ ] Rate limiting (50/hour for demo)
- [ ] Two resolution URLs (full + thumbnail)
- [ ] Attribution display (gameplay + PDFs)
- [ ] UTM parameters on all URLs
- [ ] Download endpoint trigger
- [ ] Progressive gallery loading
- [ ] Rate limit UI feedback
- [ ] Database schema update
- [ ] Migration for existing data
- [ ] Apply for production API access (5000/hour)

---

## 📚 REFERENCE LINKS

- API Docs: https://unsplash.com/documentation
- API Guidelines: https://help.unsplash.com/en/articles/2511245-unsplash-api-guidelines
- Rate Limits: https://unsplash.com/documentation#rate-limiting
- Attribution: https://help.unsplash.com/en/articles/2511315-guideline-attribution

---

**CRITICAL:** All these requirements are MANDATORY per Unsplash Terms of Service. Violation = API access revoked.
