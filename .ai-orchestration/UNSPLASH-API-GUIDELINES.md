# Unsplash API Guidelines - STRICT COMPLIANCE REQUIRED

**Date:** 2025-12-08 17:50 UTC  
**Purpose:** Ensure Holiday Bingo app adheres to ALL Unsplash API requirements  
**Severity:** CRITICAL - Violation can result in API key revocation

**Official Documentation:** https://unsplash.com/documentation

---

## 🚨 CRITICAL REQUIREMENTS (MUST IMPLEMENT)

### 1. API Attribution - MANDATORY

**Rule:** You MUST provide attribution for every image used from Unsplash.

**Required Elements:**
```
Photographer name (linked to their profile)
Unsplash (linked to unsplash.com)
"Download" link to the specific photo
```

**Correct Attribution Format:**
```html
Photo by <a href="https://unsplash.com/@username">Photographer Name</a> 
on <a href="https://unsplash.com">Unsplash</a>
```

**Implementation in Holiday Bingo:**

#### Option 1: Overlay on Game Display
```tsx
// In GameDisplay.tsx
<div className="absolute bottom-4 left-4 text-white text-sm bg-black/50 px-2 py-1 rounded">
  Photo by <a href={photoUser.link} className="underline">{photoUser.name}</a> on{' '}
  <a href="https://unsplash.com" className="underline">Unsplash</a>
</div>
```

#### Option 2: Attribution Panel
Create separate attribution section visible during game

#### Option 3: PDF Card Attribution
Include photographer credits on generated PDF cards

**VIOLATION CONSEQUENCES:**
- API key suspension
- Potential legal action
- App store rejection

---

### 2. Triggering Downloads - REQUIRED

**Rule:** You MUST trigger a download event when displaying an image to track usage.

**Endpoint:** `GET /photos/:id/download`

**Why:** This is how Unsplash compensates photographers - they get credit for views.

**Implementation:**
```go
// In pkg/unsplash/unsplash.go

// TriggerDownload notifies Unsplash that an image is being used
// MUST be called every time an image is displayed
func (c *Client) TriggerDownload(ctx context.Context, photoID string) error {
    endpoint := fmt.Sprintf("https://api.unsplash.com/photos/%s/download", photoID)
    
    req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
    if err != nil {
        return err
    }
    
    req.Header.Set("Authorization", "Client-ID "+c.apiKey)
    
    resp, err := c.client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("trigger download failed: %d", resp.StatusCode)
    }
    
    return nil
}
```

**When to Call:**
```go
// In app.go when displaying an image
func (a *App) NextImage() (GameState, error) {
    // ... existing code ...
    
    // CRITICAL: Trigger download tracking
    if a.currentImage != "" {
        photoID := extractPhotoIDFromURL(a.currentImage)
        go a.unsplash.TriggerDownload(context.Background(), photoID)
    }
    
    return a.GetGameState(), nil
}
```

---

### 3. Rate Limiting - ENFORCE STRICTLY

**Limits:**
- **Demo/Development:** 50 requests/hour
- **Production:** 5,000 requests/hour

**Current Implementation Status:**
```go
// ✅ Already implemented in pkg/unsplash/unsplash.go
const (
    DefaultDemoRateLimit = 50
    DefaultProductionRateLimit = 5000
)
```

**Headers to Monitor:**
```
X-Ratelimit-Limit: 5000
X-Ratelimit-Remaining: 4999
```

**Implementation Enhancement:**
```go
// Add header tracking to Client
type Client struct {
    apiKey      string
    rateLimiter *RateLimiter
    client      *http.Client
    
    // NEW: Track rate limit headers
    remainingRequests int
    rateLimitReset    time.Time
}

// Update after each API call
func (c *Client) updateRateLimitFromHeaders(resp *http.Response) {
    if limit := resp.Header.Get("X-Ratelimit-Limit"); limit != "" {
        // Parse and store
    }
    if remaining := resp.Header.Get("X-Ratelimit-Remaining"); remaining != "" {
        c.remainingRequests, _ = strconv.Atoi(remaining)
    }
}
```

---

### 4. Hotlinking - ALLOWED ✅

**Good News:** Direct linking to Unsplash CDN URLs is permitted and encouraged.

**Implementation:**
```go
// ✅ This is CORRECT
photoURL := photo.URLs.Regular
// Use URL directly in <img> or PDF generation
```

**CDN URLs are stable and optimized:**
- `https://images.unsplash.com/photo-[id]?w=1920&q=80`
- Parameters: `w` (width), `h` (height), `q` (quality), `fm` (format)

---

### 5. API Keys - SECURITY

**Rules:**
- ✅ NEVER commit API keys to repository
- ✅ Store in environment variables or encrypted settings
- ✅ Separate keys for dev/production

**Current Implementation (GOOD):**
```go
// In app.go - loads from settings
apiKey := settings["unsplashKey"]
```

**Enhancement - Environment Variable Fallback:**
```go
func (a *App) LoadSettings() (map[string]string, error) {
    // Try settings file first
    settings := loadFromFile()
    
    // Fallback to environment variable
    if settings["unsplashKey"] == "" {
        settings["unsplashKey"] = os.Getenv("UNSPLASH_API_KEY")
    }
    
    return settings, nil
}
```

---

## 🎯 WINTER HOLIDAY IMAGE SEARCH STRATEGY

### Inclusive Search Terms (Multi-Cultural)

**Primary Tags:**
```
winter, holiday, celebration, festive, snow, lights
```

**Religious/Cultural Specific (Balanced):**
```
christmas, hanukkah, kwanzaa, diwali, winter solstice, 
lunar new year, yule, festivus, boxing day
```

**Secular/Universal:**
```
winter wonderland, snowflakes, cozy, warm lights, 
family gathering, gift giving, winter traditions
```

**Nature/Weather:**
```
snowfall, icicles, frost, winter landscape, northern lights,
winter forest, hot cocoa, fireplace, candles
```

### Search Query Builder

**Implementation:**
```go
// In pkg/unsplash/unsplash.go or app.go

type SearchConfig struct {
    IncludeChristmas    bool
    IncludeHanukkah     bool
    IncludeKwanzaa      bool
    IncludeDiwali       bool
    IncludeSecular      bool
    Orientation         string // "landscape", "portrait", "squarish"
    MinWidth            int
    MinHeight           int
}

func BuildSearchQuery(config SearchConfig) string {
    terms := []string{"winter"}
    
    if config.IncludeChristmas {
        terms = append(terms, "christmas OR xmas")
    }
    if config.IncludeHanukkah {
        terms = append(terms, "hanukkah OR menorah")
    }
    if config.IncludeKwanzaa {
        terms = append(terms, "kwanzaa")
    }
    if config.IncludeDiwali {
        terms = append(terms, "diwali OR deepavali")
    }
    if config.IncludeSecular {
        terms = append(terms, "snow OR festive OR celebration")
    }
    
    return strings.Join(terms, " ")
}
```

### Content Filtering

**Safe Search:** Enabled by default in Unsplash API  
**Avoid:** Religious symbols that could be controversial  
**Prefer:** Universal winter imagery (snow, lights, warmth)

---

## 📋 IMPLEMENTATION CHECKLIST

### Backend (pkg/unsplash/)

- [ ] **Add TriggerDownload method** (CRITICAL)
  ```go
  func (c *Client) TriggerDownload(ctx, photoID) error
  ```

- [ ] **Store photographer info with photos**
  ```go
  type Photo struct {
      // ... existing fields
      User struct {
          Name     string `json:"name"`
          Username string `json:"username"`
          Links    struct {
              HTML string `json:"html"`
          } `json:"links"`
      } `json:"user"`
  }
  ```

- [ ] **Track rate limit headers**
  ```go
  func (c *Client) updateRateLimitFromHeaders(resp *http.Response)
  ```

- [ ] **Add search filters**
  ```go
  type SearchOptions struct {
      Query       string
      Orientation string
      PerPage     int
      Page        int
  }
  ```

- [ ] **Enhance Search method**
  ```go
  func (c *Client) Search(ctx, query string, opts *SearchOptions) ([]Photo, error)
  ```

### Frontend (React Components)

- [ ] **Add attribution overlay to GameDisplay**
  ```tsx
  <PhotoAttribution 
    photographerName={photo.user.name}
    photographerLink={photo.user.links.html}
    photoID={photo.id}
  />
  ```

- [ ] **Create PhotoAttribution component**
  ```tsx
  export function PhotoAttribution({ 
    photographerName, 
    photographerLink, 
    photoID 
  }) {
    return (
      <div className="attribution">
        Photo by <a href={photographerLink}>{photographerName}</a> on{' '}
        <a href="https://unsplash.com">Unsplash</a>
      </div>
    );
  }
  ```

- [ ] **Update Settings panel with search options**
  ```tsx
  <div>
    <Label>Include in Search:</Label>
    <Checkbox label="Christmas" />
    <Checkbox label="Hanukkah" />
    <Checkbox label="Kwanzaa" />
    <Checkbox label="Diwali" />
    <Checkbox label="Secular/Universal" />
  </div>
  ```

### Integration (app.go)

- [ ] **Call TriggerDownload on image display**
  ```go
  func (a *App) NextImage() (GameState, error) {
      // ... existing code ...
      if a.currentImage != "" {
          photoID := extractPhotoIDFromURL(a.currentImage)
          go a.unsplash.TriggerDownload(context.Background(), photoID)
      }
      return a.GetGameState(), nil
  }
  ```

- [ ] **Store photo metadata in gallery**
  ```go
  type Image struct {
      // ... existing fields
      PhotographerName string
      PhotographerLink string
      UnsplashPhotoID  string
  }
  ```

- [ ] **Add attribution to PDF cards**
  ```go
  func (g *Generator) addAttribution(pdf *gofpdf.Fpdf, img *Image) {
      pdf.SetFont("Arial", "", 8)
      text := fmt.Sprintf("Photo by %s on Unsplash", img.PhotographerName)
      pdf.Text(5, 200, text)
  }
  ```

### Documentation

- [ ] **Update README with attribution requirements**
- [ ] **Add ATTRIBUTION.md listing all photographers**
- [ ] **Include Unsplash guidelines reference**

---

## 🔍 SEARCH QUERY EXAMPLES

### Balanced Multi-Cultural Query
```
winter AND (christmas OR hanukkah OR kwanzaa OR celebration OR snow OR lights)
```

### Secular/Universal Query
```
winter AND (snow OR festive OR cozy OR lights OR celebration)
```

### Nature-Focused Query
```
winter AND (landscape OR nature OR forest OR mountains OR snowfall)
```

### Family/Indoor Query
```
winter AND (family OR gathering OR fireplace OR hot cocoa OR candles)
```

---

## ⚠️ THINGS TO AVOID

### ❌ DON'T DO:
1. **Don't skip attribution** - This is non-negotiable
2. **Don't skip download tracking** - Photographers depend on this
3. **Don't exceed rate limits** - Will result in temporary ban
4. **Don't scrape/cache images locally** - Use CDN URLs
5. **Don't remove watermarks** (none exist, but FYI)
6. **Don't use for print without permission** (PDFs might be gray area)

### ⚠️ GRAY AREAS TO CLARIFY:

**PDF Card Generation:**
- Unsplash TOS mentions "non-commercial use"
- Holiday Bingo is free software
- But distributing printed cards could be interpreted as commercial

**Recommendation:**
1. Add disclaimer in app: "Images for personal/non-commercial use only"
2. Include full attribution on each PDF page
3. Add link to photographer's Unsplash profile in PDF metadata
4. Consider reaching out to Unsplash for explicit permission for PDF use case

---

## 📊 RATE LIMIT MONITORING DASHBOARD

**Add to Settings Panel:**

```tsx
<div className="rate-limit-status">
  <h3>API Usage</h3>
  <Progress value={(remaining / limit) * 100} />
  <p>{remaining} / {limit} requests remaining</p>
  <p>Resets: {resetTime.toLocaleString()}</p>
</div>
```

---

## 🧪 TESTING COMPLIANCE

### Test Checklist:

- [ ] Attribution appears on every displayed image
- [ ] Download tracking called for each image view
- [ ] Rate limiter prevents exceeding quota
- [ ] Search returns appropriate winter holiday images
- [ ] Multi-cultural tags return diverse results
- [ ] PDF cards include photographer attribution
- [ ] Settings allow cultural preference selection

### Manual Verification:

```bash
# Check network tab for download tracking
# Should see: GET /photos/{id}/download

# Verify attribution in DOM
# Should see: <a href="https://unsplash.com/@username">

# Check rate limit headers in responses
# Should see: X-Ratelimit-Remaining decreasing
```

---

## 📞 UNSPLASH CONTACT

**For Questions:** api@unsplash.com  
**API Status:** https://status.unsplash.com/  
**Community:** https://unsplash.com/community

---

## 🎯 PRIORITY IMPLEMENTATION ORDER

### IMMEDIATE (Before Launch):
1. ✅ TriggerDownload method implementation
2. ✅ Attribution display on images
3. ✅ Store photographer metadata

### HIGH (Beta Testing):
4. ⚠️ PDF attribution on cards
5. ⚠️ Multi-cultural search options
6. ⚠️ Rate limit monitoring UI

### MEDIUM (Post-Launch):
7. 📋 ATTRIBUTION.md file generation
8. 📋 Enhanced search filters
9. 📋 Rate limit warning notifications

---

## ✅ COMPLIANCE VERIFICATION

**Before Going Live:**

```
[ ] Run: curl -H "Authorization: Client-ID [key]" https://api.unsplash.com/photos/random
[ ] Verify attribution HTML renders
[ ] Test download tracking in network tab
[ ] Confirm rate limiter blocks after limit
[ ] Check PDF cards have attribution
[ ] Review multi-cultural search results
[ ] Test with demo key (50 req/hr limit)
[ ] Upgrade to production key
```

---

**STATUS:** READY FOR IMPLEMENTATION  
**RISK LEVEL:** HIGH (Non-compliance = API suspension)  
**ESTIMATED TIME:** 2-3 hours for full compliance

**Next Steps:**
1. Codex adds TriggerDownload method
2. I add attribution to frontend during integration
3. Test compliance before production deployment

**Generated:** 2025-12-08 17:50 UTC  
**By:** GitHub Copilot (Compliance Review)  
**CRITICAL: Must implement before launch!** 🚨
