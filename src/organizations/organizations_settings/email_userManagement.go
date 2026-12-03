package organizations_settings

import (
	"fmt"
	"html"
	"net/url"
	"verkaeuferportal-backend/src/generic"
)

func sendUserInvitationEmail(email, invitationToken, organizationName string) error {
	frontendURL, err := url.Parse(generic.FrontendBaseURL)
	if err != nil || frontendURL.Host == "" || (frontendURL.Scheme != "http" && frontendURL.Scheme != "https") {
		return fmt.Errorf("invalid frontend base URL")
	}

	invitationURL := frontendURL.JoinPath("login")
	query := invitationURL.Query()
	query.Set("invitationToken", invitationToken)
	invitationURL.RawQuery = query.Encode()

	if organizationName == "" {
		organizationName = "Ihr Projekt"
	}

	htmlContent := fmt.Sprintf(`
		<p>Sehr geehrte Damen und Herren,</p>
		<p>Sie wurden eingeladen, Ihr Benutzerkonto für <strong>%s</strong> im Verkäuferportal einzurichten.</p>
		<p><a href="%s">Benutzerkonto einrichten</a></p>
		<p>Der Link ist sieben Tage gültig.</p>
		<p>Mit freundlichen Grüßen<br>Ihr Team vom Verkäuferportal</p>`,
		html.EscapeString(organizationName),
		html.EscapeString(invitationURL.String()),
	)

	return generic.SendEmail([]string{email}, "Einladung zum Verkäuferportal", htmlContent)
}
