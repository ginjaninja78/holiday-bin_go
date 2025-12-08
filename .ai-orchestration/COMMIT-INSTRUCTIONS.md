# 🚨 CRITICAL: COMMIT INSTRUCTIONS FOR AGENTS

## For CODEX (Backend Developer):

**AFTER EACH MODULE IS COMPLETE:**

1. **Run tests FIRST:**
   ```bash
   go test ./pkg/unsplash -v -cover    # For unsplash module
   go test ./pkg/gallery -v -cover     # For gallery module
   go test ./pkg/pdfgen -v -cover      # For pdfgen module
   ```

2. **Verify coverage >90%:**
   - Check the output shows "coverage: XX%"
   - Must be >90%!

3. **COMMIT when tests pass:**
   ```bash
   git add pkg/unsplash/
   git commit -m "[UNSPLASH] Add Unsplash API client with rate limiting - Coverage: XX%"

   # Or for gallery:
   git add pkg/gallery/
   git commit -m "[GALLERY] Add SQLite gallery management with LRU cache - Coverage: XX%"

   # Or for pdfgen:
   git add pkg/pdfgen/
   git commit -m "[PDFGEN] Add PDF generation with compression - Coverage: XX%"
   ```

4. **DO NOT PUSH** - I (orchestrator) will handle all pushes after QC

---

## For COPILOT (Frontend Developer):

**AFTER COMPONENTS ARE COMPLETE:**

1. **Test compilation:**
   ```bash
   # Make sure your code compiles
   ```

2. **COMMIT when ready:**
   ```bash
   git add frontend/
   git commit -m "[FRONTEND] Add React components for game display"

   # Or for Wails:
   git add cmd/main.go
   git commit -m "[WAILS] Add Wails integration and Go bindings"
   ```

3. **DO NOT PUSH** - I (orchestrator) will handle all pushes after QC

---

## ⚠️ IMPORTANT RULES:

- ✅ **DO commit** when your module is complete and tested
- ✅ **DO run tests** before committing
- ❌ **DO NOT push** to remote (I handle that)
- ❌ **DO NOT commit untested code**
- ❌ **DO NOT commit if coverage <90%**

---

## 🔄 WORKFLOW:

```
YOU: Write code
YOU: Test code (go test -cover)
YOU: Verify >90% coverage
YOU: Commit locally (git commit)
ME:  Pull your commit
ME:  Run QC pipeline
ME:  Approve and push to remote
```

---

**WHEN YOU COMMIT, I'LL SEE IT AND TAKE OVER FOR QC!**
