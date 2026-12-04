package settingo

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/big"
)

var (
	randReader io.Reader = rand.Reader
	newCipher            = aes.NewCipher
	newGCM               = cipher.NewGCM
)

const (
	aesKeySize   = 32
	gcmNonceSize = 12
	keyAlphabet  = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

// GenerateKey generates a cryptographically random alphanumeric key of the given byte
// length using `crypto/rand`. If length <= 0, it defaults to 32 bytes for AES-256-GCM;
// lengths between 1 and 4 return an error. Every returned key is guaranteed to contain
// at least one lowercase ASCII letter, one uppercase ASCII letter, and three digits.
func GenerateKey(length int) (string, error) {
	if length <= 0 {
		length = aesKeySize
	}
	if length < 5 {
		return "", fmt.Errorf("key length must be at least 5, got %d", length)
	}
	for {
		candidate, err := randomKeyCandidate(length)
		if err != nil {
			return "", err
		}
		if meetsKeyComplexity(candidate) {
			return candidate, nil
		}
	}
}

func randomKeyCandidate(length int) (string, error) {
	maxIdx := big.NewInt(int64(len(keyAlphabet)))
	buf := make([]byte, length)
	for i := 0; i < length; i++ {
		n, err := rand.Int(randReader, maxIdx)
		if err != nil {
			return "", fmt.Errorf("generating random key: %w", err)
		}
		buf[i] = keyAlphabet[n.Int64()]
	}
	return string(buf), nil
}

func meetsKeyComplexity(s string) bool {
	var hasLower, hasUpper bool
	digits := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case ch >= 'a' && ch <= 'z':
			hasLower = true
		case ch >= 'A' && ch <= 'Z':
			hasUpper = true
		case ch >= '0' && ch <= '9':
			digits++
		}
	}
	return hasLower && hasUpper && digits >= 3
}

func newAESGCM(key, nonce []byte) (cipher.AEAD, error) {
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return nil, fmt.Errorf("invalid AES key length %d (expected 16, 24, or 32 bytes)", len(key))
	}
	if len(nonce) != gcmNonceSize {
		return nil, fmt.Errorf("invalid GCM nonce length %d (expected %d bytes)", len(nonce), gcmNonceSize)
	}
	block, err := newCipher(key)
	if err != nil {
		return nil, err
	}
	return newGCM(block)
}

// Encrypt encrypts plaintext using AES-GCM (16-, 24-, or 32-byte key; 32 bytes for
// AES-256-GCM) with a freshly generated 12-byte cryptographic random nonce.
// It returns a hex-encoded payload formatted as `<24-char hex nonce><hex ciphertext+tag>`,
// suitable for storing in an environment variable paired with [Encrypted] or [SetEncrypted].
func Encrypt(key []byte, plaintext string) (string, error) {
	nonce := make([]byte, gcmNonceSize)
	if _, err := io.ReadFull(randReader, nonce); err != nil {
		return "", fmt.Errorf("generating nonce: %w", err)
	}
	ctHex, err := EncryptWithNonce(key, plaintext, nonce)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(nonce) + ctHex, nil
}

// EncryptWithNonce encrypts plaintext using AES-GCM with an explicit 12-byte nonce
// and returns the hex-encoded ciphertext and 16-byte authentication tag without
// prepending the nonce. Prefer [Encrypt] unless deterministic test vectors are required.
func EncryptWithNonce(key []byte, plaintext string, nonce []byte) (string, error) {
	aead, err := newAESGCM(key, nonce)
	if err != nil {
		return "", err
	}
	ct := aead.Seal(nil, nonce, []byte(plaintext), nil)
	return hex.EncodeToString(ct), nil
}

// Decrypt authenticates and decrypts a hex-encoded payload produced by [Encrypt]
// (`<24-char hex nonce><hex ciphertext+tag>`) using a 16-, 24-, or 32-byte AES key.
func Decrypt(key []byte, payloadHex string) (string, error) {
	raw, err := hex.DecodeString(payloadHex)
	if err != nil {
		return "", fmt.Errorf("invalid hex ciphertext: %w", err)
	}
	if len(raw) < gcmNonceSize+16 {
		return "", errors.New("encrypted payload too short to contain nonce and GCM tag")
	}
	nonce := raw[:gcmNonceSize]
	ctHex := hex.EncodeToString(raw[gcmNonceSize:])
	return DecryptWithNonce(key, ctHex, nonce)
}

// DecryptWithNonce authenticates and decrypts a hex-encoded ciphertext+tag (without
// a prepended nonce) using an explicit 12-byte nonce and a 16-, 24-, or 32-byte AES key.
func DecryptWithNonce(key []byte, ciphertextHex string, nonce []byte) (string, error) {
	aead, err := newAESGCM(key, nonce)
	if err != nil {
		return "", err
	}
	ct, err := hex.DecodeString(ciphertextHex)
	if err != nil {
		return "", fmt.Errorf("invalid hex ciphertext: %w", err)
	}
	pt, err := aead.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", fmt.Errorf("AES-GCM decryption failed: %w", err)
	}
	return string(pt), nil
}
