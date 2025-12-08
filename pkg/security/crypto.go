package security

import (
"encoding/base64"
"fmt"
"syscall"
"unsafe"
)

var (
dllcrypt32      = syscall.NewLazyDLL("Crypt32.dll")
procEncryptData = dllcrypt32.NewProc("CryptProtectData")
procDecryptData = dllcrypt32.NewProc("CryptUnprotectData")
)

type dataBlob struct {
cbData uint32
pbData *byte
}

func Encrypt(plaintext string) (string, error) {
if plaintext == "" {
return "", nil
}
var outBlob dataBlob
plainBytes := []byte(plaintext)
inBlob := dataBlob{
cbData: uint32(len(plainBytes)),
pbData: &plainBytes[0],
}
ret, _, err := procEncryptData.Call(
uintptr(unsafe.Pointer(&inBlob)),
0, 0, 0, 0, 0,
uintptr(unsafe.Pointer(&outBlob)),
)
if ret == 0 {
return "", fmt.Errorf("encryption failed: %v", err)
}
encrypted := make([]byte, outBlob.cbData)
copy(encrypted, (*[1 << 30]byte)(unsafe.Pointer(outBlob.pbData))[:outBlob.cbData:outBlob.cbData])
return base64.StdEncoding.EncodeToString(encrypted), nil
}

func Decrypt(encrypted string) (string, error) {
if encrypted == "" {
return "", nil
}
encryptedBytes, err := base64.StdEncoding.DecodeString(encrypted)
if err != nil {
return "", err
}
var outBlob dataBlob
inBlob := dataBlob{
cbData: uint32(len(encryptedBytes)),
pbData: &encryptedBytes[0],
}
ret, _, err := procDecryptData.Call(
uintptr(unsafe.Pointer(&inBlob)),
0, 0, 0, 0, 0,
uintptr(unsafe.Pointer(&outBlob)),
)
if ret == 0 {
return "", fmt.Errorf("decryption failed: %v", err)
}
decrypted := make([]byte, outBlob.cbData)
copy(decrypted, (*[1 << 30]byte)(unsafe.Pointer(outBlob.pbData))[:outBlob.cbData:outBlob.cbData])
return string(decrypted), nil
}
