package services

import (
	"html"
	"html/template"
	"strings"

	"mailer-api/internal/mailer"
)

type AnnouncementData struct {
	BaseData
	Name    string
	Subject string
	Body    template.HTML
}

func SendAnnouncementEmail(to, name, subject, body string) error {
	html, err := mailer.RenderTemplate("announcement/internal", AnnouncementData{
		BaseData: BaseData{
			Preview: subject,
		},
		Name:    name,
		Subject: subject,
		Body:    formatBody(body),
	})
	if err != nil {
		return err
	}

	return mailer.SendEmail([]string{to}, subject, html)
}

// formatBody escapes the raw body first (so any HTML/script the sender
// typed can't inject into the email), THEN converts \n into <br> and
// wraps double-newlines as paragraph breaks. Only after escaping do we
// mark it template.HTML-safe, so nothing unescaped ever reaches the template.
func formatBody(body string) template.HTML {
	escaped := html.EscapeString(body)
	paragraphs := strings.Split(escaped, "\n\n")
	for i, p := range paragraphs {
		paragraphs[i] = strings.ReplaceAll(p, "\n", "<br>")
	}
	return template.HTML("<p>" + strings.Join(paragraphs, "</p><p>") + "</p>")
}