package generic

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func SendEmail(to []string, subject, htmlContent string) error {

	if len(to) == 0 {
		return fmt.Errorf("error SendEmail: No recipients specified")
	}
	if PostmarkServerToken == "" || PostmarkFromEmail == "" || PostmarkMessageStream == "" {
		return fmt.Errorf("error SendEmail: Postmark configuration incomplete")
	}

	emailData := map[string]string{
		"From":          PostmarkFromEmail,
		"To":            strings.Join(to, ","),
		"Subject":       subject,
		"HtmlBody":      htmlContent,
		"MessageStream": PostmarkMessageStream,
	}

	jsonData, err := json.Marshal(emailData)
	if err != nil {
		return fmt.Errorf("error SendEmail: Error marshalling JSON: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, "https://api.postmarkapp.com/email", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("error SendEmail: Error creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Postmark-Server-Token", PostmarkServerToken)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error SendEmail: Error sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("error SendEmail: Error response from API: %d", resp.StatusCode)
	}

	return nil
}
