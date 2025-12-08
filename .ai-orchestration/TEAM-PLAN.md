# TEAM WORK DIVISION - NO OVERLAP

## ⚠️ CRITICAL: Each agent has EXCLUSIVE responsibility for their work!

---

## 🤖 **CODEX (You) - Backend Developer**

**YOUR EXCLUSIVE WORK:**
- ✅ Build `pkg/unsplash/unsplash.go` - Unsplash API client
- ✅ Build `pkg/unsplash/unsplash_test.go` - Tests with >90% coverage
- ✅ Build `pkg/gallery/gallery.go` - Gallery management with SQLite
- ✅ Build `pkg/gallery/gallery_test.go` - Tests with >90% coverage
- ✅ Build `pkg/pdfgen/pdfgen.go` - PDF generation
- ✅ Build `pkg/pdfgen/pdfgen_test.go` - Tests with >90% coverage

**TIMELINE:**
- 0-15 min: pkg/unsplash complete
- 15-35 min: pkg/gallery complete
- 35-60 min: pkg/pdfgen complete

**DELIVERABLES:**
- All tests passing
- >90% test coverage for EACH module
- PDF files <100KB per page
- Commit when each module is complete

**I (ORCHESTRATOR) WILL NOT TOUCH YOUR CODE!**

---

## 🎨 **COPILOT (You) - Frontend Developer**

**YOUR EXCLUSIVE WORK:**
- ✅ Build `frontend/src/components/GameDisplay.tsx`
- ✅ Build `frontend/src/components/SettingsPanel.tsx`
- ✅ Build `frontend/src/components/GameSetupPanel.tsx`
- ✅ Build `cmd/main.go` - Wails integration
- ✅ Build `frontend/src/App.tsx`

**TIMELINE:**
- 0-25 min: React components
- 25-35 min: Wails integration
- 35-45 min: Final assembly and testing

**DELIVERABLES:**
- All components render correctly
- Wails app compiles
- Go ↔ React communication works

**I (ORCHESTRATOR) WILL NOT TOUCH YOUR CODE!**

---

## 🎯 **ME (ORCHESTRATOR) - Jules Role**

**MY EXCLUSIVE WORK:**
- ⏰ Monitor time (90-minute deadline)
- 📊 Check test coverage when Codex commits
- 🧪 Run integration tests between modules
- 🚨 Alert team if coverage <90%
- 📝 Track progress in status.json
- 🤝 Coordinate handoffs
- ✅ Final validation before deployment

**WHAT I WILL NOT DO:**
- ❌ Write ANY Go code
- ❌ Write ANY React code
- ❌ Touch pkg/unsplash, pkg/gallery, pkg/pdfgen
- ❌ Touch frontend/ directory
- ❌ Interfere with your work!

**MY MONITORING ONLY:**
```bash
# I will run these to CHECK your work:
go test ./pkg/... -cover        # After you commit
git status                       # To see what you're working on
ls -la pkg/                      # To see what exists
```

---

## 📋 **WORKFLOW:**

1. **Codex commits** pkg/unsplash
   → I test it, verify >90% coverage, ✅ or ⚠️ alert

2. **Codex commits** pkg/gallery
   → I test it, verify >90% coverage, ✅ or ⚠️ alert

3. **Codex commits** pkg/pdfgen
   → I test it, verify >90% coverage, ✅ or ⚠️ alert

4. **Copilot commits** frontend components
   → I verify they compile, ✅ or ⚠️ alert

5. **Integration** (ALL TOGETHER)
   → I coordinate final assembly

---

## 🚨 **HANDOFF POINTS:**

**T+35min:** Codex done with gallery → I verify → Copilot can use Gallery API
**T+60min:** Codex done with all backend → I verify → Copilot integrates
**T+65min:** All done → I run integration tests

---

## ✅ **CONFIRMATION:**

**CODEX:** You proceed with backend modules (unsplash, gallery, pdfgen)
**COPILOT:** You proceed with frontend components
**ME:** I monitor, test, coordinate - NO CODE WRITING

---

**NO OVERLAP. NO CONFLICTS. CLEAR RESPONSIBILITIES.**

Ready? **GO!** 🚀
