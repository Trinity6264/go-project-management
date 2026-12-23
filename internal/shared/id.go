package shared

import (
	"crypto/rand"
	"encoding/hex"
)

func GenerateNewUID() (string, error) {
	b := make([]byte, 16) // 128-bit random ID
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
