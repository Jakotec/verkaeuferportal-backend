package users

import (
	"fmt"
	"html"
	"net/url"
	"verkaeuferportal-backend/src/generic"
)

func sendUserInvitationEmail(email, invitationToken, organizationName string) error {
	invitationLink := fmt.Sprintf("%s/login?invitationToken=%s", generic.FrontendBaseURL, url.QueryEscape(invitationToken))

	subject := "Einladung zum Verkäuferportal"
	title := subject
	organization := "Ihrer Organisation"
	if organizationName != "" {
		subject = fmt.Sprintf("Einladung zu %s im Verkäuferportal", organizationName)
		title = "Einladung zur Organisation " + organizationName
		organization = "der Organisation <strong>" + html.EscapeString(organizationName) + "</strong>"
	}

	htmlContent := generic.GenerateEmailHTML(
		title,
		generic.GenerateSalutation("", ""),
		fmt.Sprintf("Sie wurden eingeladen, %s beizutreten.<br><br>Bitte klicken Sie auf den folgenden Button, um Ihr Benutzerkonto im Verkäuferportal einzurichten.", organization),
		"Benutzerkonto einrichten",
		invitationLink,
		"<p>Der Link ist sieben Tage gültig. Wenn Sie diese Einladung nicht angefordert haben oder nicht zu dieser Organisation gehören, ist keine weitere Aktion erforderlich.</p>",
	)

	return generic.SendEmail([]string{email}, subject, htmlContent, nil, nil, nil, nil)
}

func sendResetPasswordEmail(email, firstName, lastName, token string) error {
	resetLink := fmt.Sprintf("%s/login?passwordResetToken=%s", generic.FrontendBaseURL, url.QueryEscape(token))

	subject := "Passwort zurücksetzen"
	htmlContent := generic.GenerateEmailHTML(
		"Passwort zurücksetzen",
		generic.GenerateSalutation(firstName, lastName),
		"Sie haben eine Anfrage zum Zurücksetzen Ihres Passworts erhalten. Klicken Sie auf den folgenden Button, um Ihr Passwort zurückzusetzen:",
		"Passwort zurücksetzen",
		resetLink,
		"Sollten Sie diese Anfrage nicht selbst gestellt haben, wenden Sie sich bitte an unseren Support unter "+generic.SupportEmailLink()+".",
	)

	return generic.SendEmail([]string{email}, subject, htmlContent, nil, nil, nil, nil)
}

func sendDeletionEmail(email, firstName, lastName string) error {
	subject := "Konto gelöscht"
	htmlContent := generic.GenerateEmailHTML(
		subject,
		generic.GenerateSalutation(firstName, lastName),
		"Ihr Konto wurde soeben gelöscht.<br><br>Falls Sie die Löschung nicht selbst veranlasst oder angefragt haben, wenden Sie sich bitte an unseren Support.",
		"",
		"",
		"Sie erreichen unseren Support unter "+generic.SupportEmailLink()+".",
	)

	return generic.SendEmail([]string{email}, subject, htmlContent, nil, nil, nil, nil)
}
