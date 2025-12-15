package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

var (
	ErrInvalidKeySize    = errors.New("invalid key size (must be 16, 24, or 32 bytes)")
	ErrInvalidCiphertext = errors.New("invalid ciphertext")
)

// GenerateKey generates a random AES key of the specified size
//
// Example:
//
//	key, err := encryption.GenerateKey(32) // 32 bytes = AES-256
func GenerateKey(size int) ([]byte, error) {
	if size != 16 && size != 24 && size != 32 {
		return nil, ErrInvalidKeySize
	}

	key := make([]byte, size)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}

	return key, nil
}

// EncryptAES encrypts plaintext using AES-GCM
//
// Example:
//
//	key := []byte("your-32-byte-key-here-123456789")
//	encrypted, err := encryption.EncryptAES([]byte("secret data"), key)
func EncryptAES(plaintext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// DecryptAES decrypts ciphertext using AES-GCM
//
// Example:
//
//	decrypted, err := encryption.DecryptAES(encrypted, key)
func DecryptAES(ciphertext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, ErrInvalidCiphertext
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt: %w", err)
	}

	return plaintext, nil
}

// EncryptString encrypts a string and returns base64-encoded result
//
// Example:
//
//	key := []byte("your-32-byte-key-here-123456789")
//	encrypted, err := encryption.EncryptString("secret message", key)
func EncryptString(plaintext string, key []byte) (string, error) {
	ciphertext, err := EncryptAES([]byte(plaintext), key)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptString decrypts a base64-encoded string
//
// Example:
//
//	decrypted, err := encryption.DecryptString(encrypted, key)
func DecryptString(ciphertext string, key []byte) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("invalid base64: %w", err)
	}

	plaintext, err := DecryptAES(data, key)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// KeyFromString derives a key from a string (padded or truncated to size)
// Note: For production, use proper key derivation (e.g., PBKDF2, scrypt, or Argon2)
//
// Example:
//
//	key := encryption.KeyFromString("my-secret-passphrase", 32)
func KeyFromString(passphrase string, size int) []byte {
	key := make([]byte, size)
	copy(key, []byte(passphrase))
	return key
}

// EncryptWithPassphrase encrypts data using a passphrase
func EncryptWithPassphrase(plaintext, passphrase string) (string, error) {
	key := KeyFromString(passphrase, 32)
	return EncryptString(plaintext, key)
}

// DecryptWithPassphrase decrypts data using a passphrase
func DecryptWithPassphrase(ciphertext, passphrase string) (string, error) {
	key := KeyFromString(passphrase, 32)
	return DecryptString(ciphertext, key)
}
