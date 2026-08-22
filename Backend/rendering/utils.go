package rendering

import (
	"bytes"
	"text/template"
)

func renderToStringDirect(tmpl *template.Template, templateName string, data interface{}) (string, error) {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, templateName, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
