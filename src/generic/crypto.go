package generic

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

// Token generation
func GenerateToken(byteLength int) (string, error) {
	bytes := make([]byte, byteLength)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("error GenerateToken: %w", err)
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}
