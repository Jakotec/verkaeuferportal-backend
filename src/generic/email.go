package generic

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
)

func SendEmail(to []string, subject, htmlContent string, attachmentData [][]byte, attachmentNames []string, cc []string, bcc []string) error {

	emailData := map[string]interface{}{
		"From":          fmt.Sprintf("%s <%s>", PostmarkSenderName, PostmarkSenderEmail),
		"Subject":       subject,
		"HtmlBody":      htmlContent,
		"MessageStream": "outbound",
	}

	if len(to) == 0 {
		return fmt.Errorf("error SendEmail: No recipients specified")
	}

	emailData["To"] = strings.Join(to, ",")

	if len(cc) > 0 {
		emailData["Cc"] = strings.Join(cc, ",")
	}

	if len(bcc) > 0 {
		emailData["Bcc"] = strings.Join(bcc, ",")
	}

	if len(attachmentData) > 0 {
		var mappedAttachments []map[string]string
		for i, data := range attachmentData {
			if data == nil || attachmentNames[i] == "" {
				continue
			}
			encoded := base64.StdEncoding.EncodeToString(data)

			ext := strings.ToLower(filepath.Ext(attachmentNames[i]))
			contentType := mime.TypeByExtension(ext)

			if contentType == "" {
				contentType = "application/octet-stream"
			}

			mappedAttachments = append(mappedAttachments, map[string]string{
				"Name":        attachmentNames[i],
				"Content":     encoded,
				"ContentType": contentType,
			})
		}
		if len(mappedAttachments) > 0 {
			emailData["Attachments"] = mappedAttachments
		}
	}

	jsonData, err := json.Marshal(emailData)
	if err != nil {
		return fmt.Errorf("error SendEmail: Error marshalling JSON: %v", err)
	}

	req, err := http.NewRequest("POST", PostmarkEndpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("error SendEmail: Error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Postmark-Server-Token", PostmarkAPIKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error SendEmail: Error sending request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("error SendEmail: Error response from API: %d", resp.StatusCode)
	}

	return nil
}

func SupportEmailLink() string {
	email := html.EscapeString(SupportEmail)
	return `<a href="mailto:` + email + `">` + email + `</a>`
}

func GenerateEmailHTML(title, salutation, message_top, buttonText, buttonLink, message_bottom string) string {
	buttonHTML := ""
	if buttonText != "" && buttonLink != "" {
		modern := fmt.Sprintf(`
        <table role="presentation" border="0" cellspacing="0" cellpadding="0" align="center" style="margin:20px auto;">
            <tr>
                <td bgcolor="%s" style="border-radius:5px;">
                    <a href="%s" target="_blank"
                       style="font-family:Arial,sans-serif;font-size:16px;
                              line-height:45px;color:#ffffff;text-decoration:none;
                              padding:0 25px;display:inline-block;font-weight:bold;">
                        %s
                    </a>
                </td>
            </tr>
        </table>
    `, PrimaryColor, buttonLink, buttonText)

		fallback := fmt.Sprintf(`
        <!--[if mso]>
        <p style="text-align:center; margin: 20px 0;">
            <a href="%s" style="font-family:Arial,sans-serif;font-size:16px;color:%s;text-decoration:underline;">
                %s
            </a>
        </p>
        <![endif]-->
    `, buttonLink, PrimaryColor, buttonText)

		buttonHTML = fallback + `<!--[if !mso]><!-->` + modern + `<!--<![endif]-->`
	}

	footerHTML := `
			<p>Mit freundlichen Grüßen<br><strong>Ihr Team von Blau Direkt</strong></p>
			<img src="https://lh3.googleusercontent.com/d/1Ia95DF38IO0zIDL59xd1Zq4wORtCV8em" alt="blau direkt" width="160" style="display:block;width:160px;height:auto !important;margin:16px 0 0 0;border:0;outline:none;text-decoration:none;">
		`

	return fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head>
			<meta charset="UTF-8">
			<title>%s</title>
			<style>
				body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
				.container { max-width: 600px; margin: 20px auto; padding: 20px; border: 1px solid #ddd; border-radius: 5px; padding: 20px; line-height: 1.6; }
				h2 { color: %s; }
				.footer { margin-top: 20px; font-size: 12px; color: #777; text-align: left; }
				.divider { border-top: 1px solid #ddd; margin: 20px 0; }
			</style>
		</head>
		<body>
			<div class="container">
				<h2>%s</h2>
				<p>%s,</p>
				<p>%s</p>
				%s
				%s
				%s
				<div class="divider"></div>

				<p class="footer">
					<strong>Rechtlicher Hinweis:</strong><br>
					Diese E-Mail samt Anhängen könnte vertrauliche/rechtlich geschützte Informationen enthalten.
					Wenn Sie nicht der richtige Empfänger sind, informieren Sie bitte umgehend den Absender und löschen diese E-Mail inklusive Anhängen.
					Das unerlaubte Kopieren oder Weitergeben dieser E-Mail ist nicht gestattet.
				</p>

				<p class="footer">
					<strong>Legal Notice:</strong><br>
					This message and any attachment(s) may contain confidential/privileged information.
					If you are not the intended recipient, please inform the sender and delete this message and any attachment(s) from your system immediately.
					Any unauthorized copying, disclosure, or distribution of the material in this email is strictly forbidden.
				</p>
			</div>
		</body>
		</html>`, title, PrimaryColor, title, salutation, message_top, buttonHTML, message_bottom, footerHTML)
}

func GenerateSalutation(firstName string, lastname string) string {
	if firstName == "" || lastname == "" {
		return "Sehr geehrte Damen und Herren"
	}

	return fmt.Sprintf("Guten Tag %s %s", firstName, lastname)
}
