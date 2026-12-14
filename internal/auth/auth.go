package auth

import (
	"crypto/rand"
	"encoding/hex"
)

func GenerateToken() (string, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", err
	}
	return hex.EncodeToString(secret), nil
}
