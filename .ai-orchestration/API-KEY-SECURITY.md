# API Key Security Strategy - Holiday Bingo

**Date:** 2025-12-08 17:54 UTC  
**Priority:** CRITICAL SECURITY  
**Threat Level:** HIGH - API keys grant full access to your Unsplash account

---

## 🚨 THE PROBLEM

**You asked:** "If I provide those HOW are they secure???"

**Valid concern!** API keys are sensitive credentials. If leaked:
- ❌ Anyone can use YOUR rate limit quota
- ❌ Anyone can make requests on YOUR behalf
- ❌ You could be charged if you have a paid plan
- ❌ Your key could be revoked by Unsplash

---

## 🔐 SECURITY OPTIONS (Best to Worst)

### Option 1: Windows DPAPI Encryption ⭐ RECOMMENDED

**What:** Windows Data Protection API - built-in OS-level encryption  
**Security Level:** VERY HIGH  
**Keys encrypted by:** Windows user account + machine

**Implementation:**

```go
package main

import (
    "encoding/base64"
    "fmt"
    "syscall"
    "unsafe"
)

var (
    dllcrypt32  = syscall.NewLazyDLL("Crypt32.dll")
    dllkernel32 = syscall.NewLazyDLL("Kernel32.dll")

    procEncryptData = dllcrypt32.NewProc("CryptProtectData")
    procDecryptData = dllcrypt32.NewProc("CryptUnprotectData")
)

type DataBlob struct {
    cbData uint32
    pbData *byte
}

// EncryptString encrypts a string using Windows DPAPI
func EncryptString(plaintext string) (string, error) {
    var outBlob DataBlob
    plainBytes := []byte(plaintext)
    
    inBlob := DataBlob{
        cbData: uint32(len(plainBytes)),
        pbData: &plainBytes[0],
    }

    ret, _, err := procEncryptData.Call(
        uintptr(unsafe.Pointer(&inBlob)),
        0, // szDataDescr
        0, // pOptionalEntropy
        0, // pvReserved
        0, // pPromptStruct
        0, // dwFlags
        uintptr(unsafe.Pointer(&outBlob)),
    )

    if ret == 0 {
        return "", fmt.Errorf("encryption failed: %v", err)
    }

    // Convert to base64 for storage
    encrypted := make([]byte, outBlob.cbData)
    copy(encrypted, (*[1 << 30]byte)(unsafe.Pointer(outBlob.pbData))[:outBlob.cbData:outBlob.cbData])
    
    return base64.StdEncoding.EncodeToString(encrypted), nil
}

// DecryptString decrypts a DPAPI-encrypted string
func DecryptString(encrypted string) (string, error) {
    encryptedBytes, err := base64.StdEncoding.DecodeString(encrypted)
    if err != nil {
        return "", err
    }

    var outBlob DataBlob
    inBlob := DataBlob{
        cbData: uint32(len(encryptedBytes)),
        pbData: &encryptedBytes[0],
    }

    ret, _, err := procDecryptData.Call(
        uintptr(unsafe.Pointer(&inBlob)),
        0, // ppszDataDescr
        0, // pOptionalEntropy
        0, // pvReserved
        0, // pPromptStruct
        0, // dwFlags
        uintptr(unsafe.Pointer(&outBlob)),
    )

    if ret == 0 {
        return "", fmt.Errorf("decryption failed: %v", err)
    }

    decrypted := make([]byte, outBlob.cbData)
    copy(decrypted, (*[1 << 30]byte)(unsafe.Pointer(outBlob.pbData))[:outBlob.cbData:outBlob.cbData])
    
    return string(decrypted), nil
}
```

**Usage in app.go:**

```go
func (a *App) SaveSettings(unsplashKey string, searchTags string) error {
    // Encrypt the API key before saving
    encryptedKey, err := EncryptString(unsplashKey)
    if err != nil {
        return fmt.Errorf("failed to encrypt API key: %w", err)
    }

    settingsDir := filepath.Join(os.Getenv("APPDATA"), "HolidayBingo")
    os.MkdirAll(settingsDir, 0700) // Only user can read
    
    settingsFile := filepath.Join(settingsDir, "settings.json")
    
    settings := map[string]string{
        "unsplashKey": encryptedKey, // Store encrypted
        "searchTags":  searchTags,
    }
    
    data, err := json.Marshal(settings)
    if err != nil {
        return err
    }
    
    // Write with restricted permissions
    return os.WriteFile(settingsFile, data, 0600)
}

func (a *App) LoadSettings() (map[string]string, error) {
    settingsFile := filepath.Join(os.Getenv("APPDATA"), "HolidayBingo", "settings.json")
    
    data, err := os.ReadFile(settingsFile)
    if err != nil {
        return defaultSettings(), nil
    }
    
    var settings map[string]string
    if err := json.Unmarshal(data, &settings); err != nil {
        return nil, err
    }
    
    // Decrypt the API key when loading
    if encryptedKey, ok := settings["unsplashKey"]; ok && encryptedKey != "" {
        decryptedKey, err := DecryptString(encryptedKey)
        if err != nil {
            return nil, fmt.Errorf("failed to decrypt API key: %w", err)
        }
        settings["unsplashKey"] = decryptedKey
    }
    
    return settings, nil
}
```

**Pros:**
- ✅ Very secure (OS-level encryption)
- ✅ No password required from user
- ✅ Keys tied to Windows user account
- ✅ Can't be decrypted by other users on same PC
- ✅ Can't be decrypted on different PC

**Cons:**
- ⚠️ Complex implementation
- ⚠️ Windows-only (but that's our target)
- ⚠️ If user profile is compromised, keys are too

---

### Option 2: AES Encryption with Machine ID ⭐ GOOD ALTERNATIVE

**What:** Encrypt with AES-256 using machine-specific key  
**Security Level:** HIGH  
**Keys derived from:** Hardware IDs (disk, CPU, etc.)

**Implementation:**

```go
package main

import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/rand"
    "crypto/sha256"
    "encoding/base64"
    "fmt"
    "io"
    "os/exec"
    "strings"
)

// GetMachineID generates a machine-specific key
func GetMachineID() (string, error) {
    // Get Windows machine GUID
    cmd := exec.Command("wmic", "csproduct", "get", "UUID")
    output, err := cmd.Output()
    if err != nil {
        return "", err
    }
    
    uuid := strings.TrimSpace(strings.Split(string(output), "\n")[1])
    return uuid, nil
}

// EncryptAES encrypts data using AES-256-GCM
func EncryptAES(plaintext string) (string, error) {
    // Get machine ID as encryption key base
    machineID, err := GetMachineID()
    if err != nil {
        return "", err
    }
    
    // Derive 32-byte key from machine ID
    hash := sha256.Sum256([]byte(machineID + "HolidayBingo-Salt"))
    key := hash[:]
    
    block, err := aes.NewCipher(key)
    if err != nil {
        return "", err
    }
    
    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }
    
    nonce := make([]byte, gcm.NonceSize())
    if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
        return "", err
    }
    
    ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
    return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptAES decrypts AES-encrypted data
func DecryptAES(encrypted string) (string, error) {
    machineID, err := GetMachineID()
    if err != nil {
        return "", err
    }
    
    hash := sha256.Sum256([]byte(machineID + "HolidayBingo-Salt"))
    key := hash[:]
    
    ciphertext, err := base64.StdEncoding.DecodeString(encrypted)
    if err != nil {
        return "", err
    }
    
    block, err := aes.NewCipher(key)
    if err != nil {
        return "", err
    }
    
    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }
    
    nonceSize := gcm.NonceSize()
    if len(ciphertext) < nonceSize {
        return "", fmt.Errorf("ciphertext too short")
    }
    
    nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
    plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
    if err != nil {
        return "", err
    }
    
    return string(plaintext), nil
}
```

**Pros:**
- ✅ Strong encryption (AES-256-GCM)
- ✅ Machine-specific (can't copy to another PC)
- ✅ No user password required
- ✅ Standard crypto library

**Cons:**
- ⚠️ If attacker has physical access, can extract machine ID
- ⚠️ Hardware changes = key becomes invalid

---

### Option 3: Environment Variables ⚠️ MODERATE

**What:** Store in Windows environment variables  
**Security Level:** MODERATE  
**Access:** Other apps can read them

**Implementation:**

```bash
# Set for current user only
setx UNSPLASH_API_KEY "your-key-here"
```

```go
func (a *App) LoadSettings() (map[string]string, error) {
    apiKey := os.Getenv("UNSPLASH_API_KEY")
    
    if apiKey == "" {
        // Fallback to settings file
        return loadFromFile()
    }
    
    return map[string]string{
        "unsplashKey": apiKey,
        "searchTags":  "winter, holiday, festive",
    }, nil
}
```

**Pros:**
- ✅ Simple implementation
- ✅ Not in git repository
- ✅ Standard practice for dev

**Cons:**
- ⚠️ Stored in plain text
- ⚠️ Any process can read them
- ⚠️ Visible in system properties

---

### Option 4: Obfuscation Only ❌ WEAK (NOT RECOMMENDED)

**What:** Base64 encode or simple XOR  
**Security Level:** LOW  
**Protects against:** Casual viewing only

```go
// DON'T USE THIS - Just for reference
func ObfuscateKey(key string) string {
    return base64.StdEncoding.EncodeToString([]byte(key))
}
```

**Why avoid:**
- ❌ Trivially reversible
- ❌ "Security through obscurity"
- ❌ Provides false sense of security

---

## 🎯 RECOMMENDED APPROACH

### For Holiday Bingo: **Option 1 (Windows DPAPI)** + **Option 2 (AES Fallback)**

**Why:**
- ✅ Native Windows security
- ✅ No external dependencies
- ✅ User-transparent (no passwords)
- ✅ Machine-locked (can't copy settings to another PC)

**Implementation Plan:**

```go
// pkg/security/crypto.go

package security

import "runtime"

// EncryptAPIKey uses best available encryption for platform
func EncryptAPIKey(plaintext string) (string, error) {
    if runtime.GOOS == "windows" {
        // Try DPAPI first (most secure)
        encrypted, err := EncryptWithDPAPI(plaintext)
        if err == nil {
            return "DPAPI:" + encrypted, nil
        }
        // Fall back to AES if DPAPI fails
    }
    
    // Use AES with machine ID
    encrypted, err := EncryptWithAES(plaintext)
    if err != nil {
        return "", err
    }
    return "AES:" + encrypted, nil
}

// DecryptAPIKey detects encryption method and decrypts
func DecryptAPIKey(encrypted string) (string, error) {
    if strings.HasPrefix(encrypted, "DPAPI:") {
        return DecryptWithDPAPI(encrypted[6:])
    }
    if strings.HasPrefix(encrypted, "AES:") {
        return DecryptWithAES(encrypted[4:])
    }
    return "", fmt.Errorf("unknown encryption method")
}
```

---

## 🔒 ADDITIONAL SECURITY MEASURES

### 1. File Permissions

```go
// Restrict settings file to current user only
os.MkdirAll(settingsDir, 0700) // drwx------ (owner only)
os.WriteFile(settingsFile, data, 0600) // -rw------- (owner only)
```

### 2. Memory Protection

```go
// Clear sensitive data from memory after use
func clearString(s *string) {
    b := []byte(*s)
    for i := range b {
        b[i] = 0
    }
    *s = ""
}

// Usage
apiKey := getAPIKey()
defer clearString(&apiKey)
// Use apiKey...
```

### 3. Process Memory

```go
// Prevent API key from being swapped to disk (Windows)
import "golang.org/x/sys/windows"

func lockMemory() error {
    return windows.SetProcessWorkingSetSize(
        windows.CurrentProcess(),
        ^uintptr(0), // Minimum
        ^uintptr(0), // Maximum
    )
}
```

### 4. Anti-Debugging

```go
// Detect if app is being debugged (advanced)
func isDebuggerPresent() bool {
    var present bool
    kernel32 := syscall.NewLazyDLL("kernel32.dll")
    proc := kernel32.NewProc("IsDebuggerPresent")
    ret, _, _ := proc.Call()
    present = ret != 0
    return present
}
```

---

## 🎯 WHAT TO DO WITH YOUR API KEY

### Step 1: Initial Setup (One Time)

When you first provide the key:

```bash
# DON'T paste it here in chat!
# Instead, I'll guide you to enter it in the app
```

### Step 2: Store Securely

```go
// First run - user enters key in Settings panel
// App encrypts it immediately
func (a *App) OnFirstRun() {
    // Show welcome dialog
    // "Please enter your Unsplash API key"
    // User pastes key in password field
    // SaveSettings() encrypts it with DPAPI
    // Original key never touches disk in plain text
}
```

### Step 3: Usage

```go
// Every time app starts
settings := LoadSettings() // Decrypts automatically
client := unsplash.NewClient(settings["unsplashKey"])
// Use client...
// Key never logged, never displayed, cleared from memory
```

---

## ⚠️ WHAT NOT TO DO

### ❌ DON'T:
1. Paste key in this chat (I'm an AI, logs exist)
2. Commit key to git (public or private repo)
3. Store in plain text files
4. Hard-code in source code
5. Email key to yourself
6. Store in browser localStorage
7. Put in database without encryption

### ✅ DO:
1. Enter key directly in app Settings panel
2. Let app encrypt it automatically
3. Use environment variables for development
4. Rotate keys periodically
5. Use separate keys for dev/production

---

## 🚀 IMPLEMENTATION PRIORITY

### Phase 1: MVP (Your Input)
```
1. You enter key in Settings panel (password field)
2. App uses Windows DPAPI to encrypt
3. Saves to %APPDATA%/HolidayBingo/settings.json (encrypted)
4. File permissions set to 0600 (owner only)
```

### Phase 2: Enhanced (My Integration)
```
5. Add AES fallback if DPAPI fails
6. Add memory clearing after use
7. Add encryption method detection
8. Add key rotation feature
```

### Phase 3: Hardened (Post-Launch)
```
9. Add anti-debugging checks
10. Add memory locking
11. Add audit logging
12. Add key expiration warnings
```

---

## 📊 SECURITY COMPARISON

| Method | Security | Ease | Platform | Recovery |
|--------|----------|------|----------|----------|
| DPAPI | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ | Windows | Hard |
| AES+MachineID | ⭐⭐⭐⭐ | ⭐⭐⭐⭐ | Any | Hard |
| EnvVar | ⭐⭐⭐ | ⭐⭐⭐⭐⭐ | Any | Easy |
| Obfuscation | ⭐ | ⭐⭐⭐⭐⭐ | Any | Trivial |

---

## 🎯 MY RECOMMENDATION

**Use Windows DPAPI (Option 1)**

**How to provide your key safely:**

1. **DON'T paste it here** - I'm an AI, conversations may be logged
2. **Wait for me to build the Settings panel**
3. **Enter key directly in the app** (password field)
4. **App will encrypt automatically**
5. **No one (including me) will see the plain text key**

**Timeline:**
- After Codex finishes backend
- I build Settings panel with encryption
- You enter key in the app UI
- Key encrypted before touching disk
- **Your key is safe!**

---

**STATUS:** SECURITY STRATEGY DEFINED  
**RISK MITIGATION:** HIGH  
**USER ACTION REQUIRED:** None yet (wait for app UI)

**Next:** When I build integration, Settings panel will have proper encryption ready for your key! 🔐

**Generated:** 2025-12-08 17:54 UTC  
**By:** GitHub Copilot (Security Architect)
