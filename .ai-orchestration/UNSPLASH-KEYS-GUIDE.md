# Unsplash API Keys - Which Ones Do You Need?

**Date:** 2025-12-08 18:21 UTC

---

## 🔑 UNSPLASH PROVIDES THREE KEYS:

1. **Application ID** - Unique identifier for your app
2. **Access Key** - Used for public/read-only operations (DEMO MODE)
3. **Secret Key** - Used for OAuth authentication (USER LOGIN)

---

## ✅ FOR OUR USE CASE - YOU ONLY NEED:

### **Access Key** (Public API - Demo Tier)

**Why?**
- We're doing **read-only** operations (search & download images)
- No user authentication required
- Public image library access
- 50 requests/hour limit (demo tier)

**What we do:**
- Search for winter holiday images
- Get image URLs
- Display in app
- No user login/OAuth needed

---

## ❌ YOU DON'T NEED:

### **Secret Key** - Skip this!

**Why not?**
- Only needed for OAuth authentication
- Used when users log in with Unsplash accounts
- Used for write operations (upload photos, etc.)
- We're not doing any of that

### **Application ID** - Skip this too!

**Why not?**
- Just a unique identifier
- Not used in API requests
- Access Key is sufficient

---

## 📋 IMPLEMENTATION:

### **secrets.json Format:**

```json
{
  "unsplashAccessKey": "YOUR_ACCESS_KEY_HERE",
  "searchTags": "winter, holiday, festive, snow, christmas, hanukkah, kwanzaa"
}
```

**DO NOT** include Secret Key or Application ID in the file.

---

## 🔧 HOW IT WORKS:

### **API Request Headers:**

```
Authorization: Client-ID YOUR_ACCESS_KEY_HERE
```

That's it! Simple authentication for read-only access.

---

## 🚀 SETUP STEPS:

1. **Copy template:**
   ```powershell
   cd holiday-bingo
   copy secrets.json.template secrets.json
   ```

2. **Edit secrets.json:**
   ```json
   {
     "unsplashAccessKey": "paste-your-access-key-here",
     "searchTags": "winter, holiday, festive, snow, christmas"
   }
   ```

3. **That's it!** Access Key is all you need.

---

## 🔒 SECURITY:

- **Access Key** = Public-ish (safe to use client-side)
- **Secret Key** = PRIVATE (never expose, only server-side OAuth)

Since we're doing read-only public image access, Access Key is perfect and safe.

---

## 📊 RATE LIMITS WITH ACCESS KEY:

**Demo Tier (Free):**
- 50 requests per hour
- Sufficient for our use case
- Resets every hour

**Production Tier (Apply on Unsplash):**
- 5,000 requests per hour
- Once app is live and working

---

## ⚠️ IMPORTANT:

**DO NOT commit secrets.json to git!**
- Already in `.gitignore`
- Only for local development/testing
- Production: Use Settings UI (DPAPI encrypted)

---

## 🎯 NEXT STEP:

**Just give me your Access Key** and I'll:
1. Create secrets.json with proper format
2. Update code to use "unsplashAccessKey" field
3. Test real image fetching
4. Build production .exe

**Ready? Paste your Access Key below!** 🔑
