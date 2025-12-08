# Holiday Bingo - Deployment Guide

## 🚀 Quick Start (Automated Build)

### Step 1: Upload Code to GitHub

1. **Download the project archive:**
   - The complete project is in `/home/ubuntu/holiday-bin_go/`
   - Or download `holiday-bin_go-initial.tar.gz`

2. **Extract and push to GitHub:**
   ```bash
   # Extract archive (if using tar.gz)
   tar -xzf holiday-bin_go-initial.tar.gz
   cd holiday-bin_go
   
   # Initialize git and push
   git init
   git add .
   git commit -m "Initial commit: Holiday Bingo v1.0"
   git branch -M main
   git remote add origin https://github.com/ginjaninja78/holiday-bin_go.git
   git push -u origin main
   ```

3. **Alternative: Use GitHub Desktop or Web UI:**
   - Go to https://github.com/ginjaninja78/holiday-bin_go
   - Click "Add file" → "Upload files"
   - Drag and drop all files from the project directory
   - Commit changes

### Step 2: Wait for GitHub Actions

1. Go to https://github.com/ginjaninja78/holiday-bin_go/actions
2. The "Build and Release" workflow will automatically start
3. Wait for the build to complete (~5-10 minutes)
4. Download the Windows binary from the "Artifacts" section

### Step 3: Run the Application

1. Extract the downloaded artifact
2. Run `holiday-bingo-windows.exe`
3. Configure Unsplash API key in Settings
4. Start playing!

---

## 🛠️ Manual Build (If Automated Build Fails)

### Prerequisites

- Windows 11 (or Windows 10 with WebView2)
- Go 1.22+ ([Download](https://golang.org/dl/))
- Node.js 18+ ([Download](https://nodejs.org/))
- Git ([Download](https://git-scm.com/))

### Build Steps

```bash
# Clone repository
git clone https://github.com/ginjaninja78/holiday-bin_go.git
cd holiday-bin_go

# Install Go dependencies
go mod download

# Run tests to verify everything works
go test ./... -v

# Build the application
go build -ldflags="-s -w" -o holiday-bingo-windows.exe ./cmd/main.go

# Run the application
./holiday-bingo-windows.exe
```

---

## 🤖 GitHub Copilot Automation

The repository includes comprehensive automation instructions in `.github/copilot-instructions.md`.

### Automatic Features

1. **Issue Auto-Resolution:**
   - Create a bug report issue
   - GitHub Copilot automatically creates a fix PR
   - Review and merge

2. **Automated Testing:**
   - Every push runs full test suite
   - Coverage reports generated automatically
   - Build artifacts uploaded

3. **Automated Releases:**
   - Tag a commit with `v1.0.0` format
   - GitHub Actions builds and creates release
   - Windows binary automatically attached

### Triggering Copilot Workspace

1. Go to your repository
2. Click "Code" → "Open with Codespaces" or "Open in GitHub Copilot Workspace"
3. Copilot will read `.github/copilot-instructions.md`
4. It will automatically complete remaining modules from `TODO.md`

---

## 📋 Remaining Work (For Copilot or Manual Completion)

See `TODO.md` for detailed task list. High-priority items:

### 1. Unsplash API Client (`pkg/unsplash`)
- Implement API client with rate limiting
- Add concurrent image downloads
- Write comprehensive tests
- **Estimated:** 4-6 hours

### 2. Gallery Management (`pkg/gallery`)
- Implement SQLite database
- Add LRU cache eviction
- Implement refresh logic
- **Estimated:** 6-8 hours

### 3. PDF Generation (`pkg/pdfgen`)
- Implement card generation with compression
- Add batch processing
- Optimize for file size (<100KB per page)
- **Estimated:** 8-10 hours

### 4. React Frontend
- Build all UI components
- Integrate with backend
- Add Wails bindings
- **Estimated:** 10-12 hours

**Total Remaining Effort:** ~30-40 hours (can be parallelized with Copilot)

---

## 🔧 Configuration

### Unsplash API Setup

1. Create account at [unsplash.com](https://unsplash.com)
2. Register app at [unsplash.com/oauth/applications](https://unsplash.com/oauth/applications)
3. Copy Access Key
4. In app: Settings → Unsplash → Paste API key

### Initial Gallery Population

The app ships with 40 AI-generated images. To add more:

1. Configure Unsplash API key
2. Go to Settings → Unsplash
3. Set search tags: "winter holiday decorations, snow, festive"
4. Click "Refresh Gallery" → "Fill to 200 images"
5. Review and approve images

---

## 🐛 Troubleshooting

### Build Fails

**Problem:** `go build` fails with dependency errors

**Solution:**
```bash
go mod tidy
go mod download
go build ./cmd/main.go
```

### Tests Fail

**Problem:** Tests fail with "no such file or directory"

**Solution:**
```bash
# Ensure you're in project root
cd /path/to/holiday-bin_go

# Run tests with verbose output
go test ./... -v
```

### GitHub Actions Fails

**Problem:** Windows build fails in GitHub Actions

**Solution:**
1. Check the Actions log for specific error
2. Common issues:
   - Missing dependencies (add to `go.mod`)
   - Test failures (fix tests locally first)
   - Build configuration (check `build.yml`)

### Permission Denied on Push

**Problem:** `git push` fails with 403 error

**Solution:**
```bash
# Use GitHub CLI instead
gh auth login
cd holiday-bin_go
gh repo sync
```

Or use GitHub Desktop / Web UI to upload files.

---

## 📞 Getting Help

### GitHub Issues
Create an issue at https://github.com/ginjaninja78/holiday-bin_go/issues

The "Report Error" button in the app automatically creates issues.

### GitHub Copilot
Tag `@github-copilot` in issues for automated assistance.

### Documentation
- Architecture: `docs/ARCHITECTURE.md` (to be created)
- API Reference: `docs/API.md` (to be created)
- Testing Guide: `docs/TESTING.md` (to be created)

---

## ✅ Verification Checklist

After deployment, verify:

- [ ] Repository is public and accessible
- [ ] GitHub Actions workflow runs successfully
- [ ] Tests pass (>90% coverage)
- [ ] Windows binary builds without errors
- [ ] Application launches on Windows 11
- [ ] Unsplash API integration works
- [ ] PDF generation works
- [ ] All 40 images load correctly

---

## 🎯 Next Steps

1. **Push code to GitHub** (see Step 1 above)
2. **Wait for automated build** (see Step 2 above)
3. **Download and test** Windows binary
4. **Configure Unsplash API** key
5. **Generate test PDFs** to verify functionality
6. **Report any issues** via GitHub Issues

---

**Need immediate help?** Check `TODO.md` for detailed implementation guidance or create a GitHub issue for Copilot assistance.
