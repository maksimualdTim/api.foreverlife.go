package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

const tokenSize = 32

func GenerateToken() (string, error) {
	data := make([]byte, tokenSize)

	if _, err := rand.Read(data); err != nil {
		return "", fmt.Errorf("generate random token: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(data), nil
}

func HashToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))

	return hash[:]
}
