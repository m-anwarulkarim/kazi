// Package settingscrypt encrypts secret admin settings (gateway credentials) at rest
// with AES-256-GCM. Ciphertext is stored as "enc:v1:<base64(nonce|ciphertext)>".
package settingscrypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log"
	"os"
	"strings"
	"sync"
)

const Prefix = "enc:v1:"

var (
	mu        sync.RWMutex
	key       []byte
	keyLoaded bool
)

// Configure sets the key. encKeyHex must be 64 hex chars (32 bytes). When it is empty or
// invalid, a stable key is derived from fallbackSecret (the JWT secret) so existing
// ciphertext stays readable across restarts; a warning is logged.
func Configure(encKeyHex, fallbackSecret string) {
	mu.Lock()
	defer mu.Unlock()
	encKeyHex = strings.TrimSpace(encKeyHex)
	if b, err := hex.DecodeString(encKeyHex); err == nil && len(b) == 32 {
		key = b
		keyLoaded = true
		return
	}
	if fallbackSecret == "" {
		fallbackSecret = "kazi-insecure-dev-fallback"
	}
	log.Printf("WARNING: SETTINGS_ENC_KEY is missing or not 64 hex chars; deriving the settings encryption key from the app secret. Set SETTINGS_ENC_KEY for production.")
	sum := sha256.Sum256([]byte("kazi-settings-v1|" + fallbackSecret))
	key = sum[:]
	keyLoaded = true
}

func ensureKey() []byte {
	mu.RLock()
	if keyLoaded {
		defer mu.RUnlock()
		return key
	}
	mu.RUnlock()
	Configure(os.Getenv("SETTINGS_ENC_KEY"), os.Getenv("JWT_ACCESS_SECRET"))
	mu.RLock()
	defer mu.RUnlock()
	return key
}

// IsEncrypted reports whether s carries the ciphertext prefix.
func IsEncrypted(s string) bool { return strings.HasPrefix(s, Prefix) }

// Encrypt returns the ciphertext for plain. Already-encrypted and empty values are returned unchanged.
func Encrypt(plain string) (string, error) {
	if plain == "" || IsEncrypted(plain) {
		return plain, nil
	}
	gcm, err := newGCM()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return Prefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt returns the plaintext. Values without the prefix (legacy plaintext) are returned unchanged.
func Decrypt(s string) (string, error) {
	if !IsEncrypted(s) {
		return s, nil
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(s, Prefix))
	if err != nil {
		return "", err
	}
	gcm, err := newGCM()
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("settingscrypt: ciphertext too short")
	}
	plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// MustDecrypt returns the plaintext, or "" when decryption fails (wrong key / corrupt value).
func MustDecrypt(s string) string {
	p, err := Decrypt(s)
	if err != nil {
		return ""
	}
	return p
}

func newGCM() (cipher.AEAD, error) {
	block, err := aes.NewCipher(ensureKey())
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
