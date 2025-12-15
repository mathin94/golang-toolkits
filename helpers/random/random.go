package random

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"math/big"
	"strings"
)

const (
	// Character sets
	Lowercase  = "abcdefghijklmnopqrstuvwxyz"
	Uppercase  = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	Digits     = "0123456789"
	Symbols    = "!@#$%^&*()-_=+[]{}|;:,.<>?"
	Alphanumeric = Lowercase + Uppercase + Digits
)

// String generates a random string of the specified length using the given charset
//
// Example:
//
//	result := random.String(10, random.Alphanumeric)
func String(length int, charset string) (string, error) {
	if length <= 0 {
		return "", nil
	}
	if charset == "" {
		charset = Alphanumeric
	}

	result := make([]byte, length)
	charsetLen := big.NewInt(int64(len(charset)))

	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", err
		}
		result[i] = charset[num.Int64()]
	}

	return string(result), nil
}

// AlphanumericString generates a random alphanumeric string
//
// Example:
//
//	result := random.AlphanumericString(16)
func AlphanumericString(length int) (string, error) {
	return String(length, Alphanumeric)
}

// NumericString generates a random numeric string
func NumericString(length int) (string, error) {
	return String(length, Digits)
}

// Int generates a random integer between min and max (inclusive)
//
// Example:
//
//	result := random.Int(1, 100)
func Int(min, max int) (int, error) {
	if min > max {
		return 0, fmt.Errorf("min cannot be greater than max")
	}

	diff := max - min + 1
	n, err := rand.Int(rand.Reader, big.NewInt(int64(diff)))
	if err != nil {
		return 0, err
	}

	return int(n.Int64()) + min, nil
}

// Int64 generates a random int64 between min and max (inclusive)
func Int64(min, max int64) (int64, error) {
	if min > max {
		return 0, fmt.Errorf("min cannot be greater than max")
	}

	diff := max - min + 1
	n, err := rand.Int(rand.Reader, big.NewInt(diff))
	if err != nil {
		return 0, err
	}

	return n.Int64() + min, nil
}

// Bytes generates random bytes of the specified length
func Bytes(length int) ([]byte, error) {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		return nil, err
	}
	return b, nil
}

// Base64 generates a random base64-encoded string
//
// Example:
//
//	result := random.Base64(32) // 32 bytes encoded to base64
func Base64(length int) (string, error) {
	b, err := Bytes(length)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

// URLSafeBase64 generates a random URL-safe base64-encoded string
func URLSafeBase64(length int) (string, error) {
	b, err := Bytes(length)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// Hex generates a random hexadecimal string
//
// Example:
//
//	result := random.Hex(16) // 32-character hex string
func Hex(length int) (string, error) {
	b, err := Bytes(length)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", b), nil
}

// UUID generates a random UUID v4
func UUID() (string, error) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	// Set version (4) and variant bits
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// Token generates a cryptographically secure random token
//
// Example:
//
//	token := random.Token(32) // 32-byte token
func Token(length int) (string, error) {
	b, err := Bytes(length)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// Password generates a random password with specified requirements
//
// Example:
//
//	pwd := random.Password(16, true, true, true) // 16 chars with upper, digits, symbols
func Password(length int, includeUpper, includeDigits, includeSymbols bool) (string, error) {
	charset := Lowercase
	if includeUpper {
		charset += Uppercase
	}
	if includeDigits {
		charset += Digits
	}
	if includeSymbols {
		charset += Symbols
	}

	return String(length, charset)
}

// Choose randomly selects one element from a slice
//
// Example:
//
//	options := []string{"apple", "banana", "orange"}
//	choice := random.Choose(options)
func Choose[T any](items []T) (T, error) {
	var zero T
	if len(items) == 0 {
		return zero, fmt.Errorf("cannot choose from empty slice")
	}

	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(items))))
	if err != nil {
		return zero, err
	}

	return items[n.Int64()], nil
}

// Shuffle randomly shuffles a slice
func Shuffle[T any](items []T) error {
	for i := len(items) - 1; i > 0; i-- {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return err
		}
		j := n.Int64()
		items[i], items[j] = items[j], items[i]
	}
	return nil
}

// Sample randomly selects n unique elements from a slice
func Sample[T any](items []T, n int) ([]T, error) {
	if n > len(items) {
		n = len(items)
	}

	// Create a copy to avoid modifying original
	copied := make([]T, len(items))
	copy(copied, items)

	if err := Shuffle(copied); err != nil {
		return nil, err
	}

	return copied[:n], nil
}

// Bool generates a random boolean
func Bool() (bool, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(2))
	if err != nil {
		return false, err
	}
	return n.Int64() == 1, nil
}

// Code generates a random numeric code (like OTP)
//
// Example:
//
//	code := random.Code(6) // "123456"
func Code(digits int) (string, error) {
	if digits <= 0 {
		return "", fmt.Errorf("digits must be positive")
	}

	var code strings.Builder
	for i := 0; i < digits; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		code.WriteString(fmt.Sprintf("%d", n.Int64()))
	}

	return code.String(), nil
}
