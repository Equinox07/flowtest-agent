package secrets

import (
	"errors"
)

// Crypto provides AES-GCM encryption/decryption routines for secrets.
type Crypto struct {
	// key []byte // AES-256 key
}

// NewCrypto initializes the crypto utilities (currently a stub for MVP).
func NewCrypto() *Crypto {
	return &Crypto{}
}

// Encrypt encrypts a plaintext string.
func (c *Crypto) Encrypt(plaintext string) (string, error) {
	return "", errors.New("encryption not yet implemented")
}

// Decrypt decrypts a ciphertext string.
func (c *Crypto) Decrypt(ciphertext string) (string, error) {
	return "", errors.New("decryption not yet implemented")
}
