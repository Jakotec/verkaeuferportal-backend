package generic

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type TurnstileResponse struct {
	Success    bool     `json:"success"`
	ErrorCodes []string `json:"error-codes"`
}

func ValidateTurnstile(token string) error {
	if token == "" {
		return fmt.Errorf("turnstile token missing")
	}

	if TurnStileSecretKey == "" {
		return fmt.Errorf("turnstile secret key missing")
	}

	form := url.Values{}
	form.Set("secret", TurnStileSecretKey)
	form.Set("response", token)

	req, err := http.NewRequest("POST", "https://challenges.cloudflare.com/turnstile/v0/siteverify", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var result TurnstileResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}

	if !result.Success {
		return fmt.Errorf("invalid turnstile token")
	}

	return nil
}
