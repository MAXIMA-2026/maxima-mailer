package services 

import (
	"bytes"
	"html/template"
	"path/filepath"
)

type BaseData struct {
	Preview 	string
	BannerUrl 	string
}

type WelcomeData struct {
	BaseData 
	Name 		string 
	NIM			string
}

func RenderTemplate(templateName string, data any) (string, error) {
	tmpl, err := template.ParseFiles(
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