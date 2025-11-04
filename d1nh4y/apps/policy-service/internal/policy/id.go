package policy

import (
	"crypto/rand"
	"encoding/hex"
)

// generateID produces a 16-byte random identifier encoded as hex.
func generateID() string {
	buf := make([]byte, 16)
	_, err := rand.Read(buf)
	if err != nil {
		return ""
	}
	return hex.EncodeToString(buf)
}

// GenerateID exposes the identifier helper for other packages.
func GenerateID() string {
	return generateID()
}

