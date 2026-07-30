package mailer

import (
	"bytes"
	"html/template"
	"path/filepath"
)

func RenderTemplate(templateName string, data any) (string, error) {
	funcMap := template.FuncMap{
		"rupiah": formatRupiah,
	}

	tmpl, err := template.New("base").
		Funcs(funcMap).
		ParseFiles(
			filepath.Join("internal", "mailer", "templates", "base.html"),
			filepath.Join("internal", "mailer", "templates", "email", templateName+".html"),
		)

	if err != nil {
		return "", err
	}

	var buff bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buff, "base", data); err != nil {
		return "", err
	}

	return buff.String(), nil
}
