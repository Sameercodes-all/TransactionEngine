package utils

import (
	"crypto/sha256"
	"encoding/hex"
)

// HashPIN computes the SHA256 hash of a PIN string.
func HashPIN(pin string) string {
	hash := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(hash[:])
}

// ComparePIN compares a plaintext PIN with a stored hash.
func ComparePIN(pin, storedHash string) bool {
	return HashPIN(pin) == storedHash
}
