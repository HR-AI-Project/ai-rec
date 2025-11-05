package util

import (
	"crypto/sha256"
	"encoding/base64"
)

// HashToken returns a base64-encoded SHA-256 digest of the provided token.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return base64.StdEncoding.EncodeToString(sum[:])
}
