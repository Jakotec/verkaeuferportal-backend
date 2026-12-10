package generic

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// Token generation
func GenerateToken(byteLength int) (string, error) {
	bytes := make([]byte, byteLength)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("error GenerateToken: %w", err)
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// Password hashing
func HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("error HashPassword: Password hashing failed: %w", err)
	}
	return string(hashed), nil
}
