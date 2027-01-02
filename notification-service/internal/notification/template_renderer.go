package notification

import (
    "bytes"
    "text/template"
)

func RenderTemplate(t Template, data map[string]string) (string, string, error) {
    subject, err := renderText(t.Subject, data)
    if err != nil {
        return "", "", err
    }

    body, err := renderText(t.Body, data)
    if err != nil {
        return "", "", err
    }

    return subject, body, nil
}

func renderText(text string, data map[string]string) (string, error) {
    tmpl, err := template.New("notification").
		Option("missingkey=error").
		Parse(text)
    if err != nil {
        return "", err
    }

    var buf bytes.Buffer

    if err := tmpl.Execute(&buf, data); err != nil {
        return "", err
    }

    return buf.String(), nil
}