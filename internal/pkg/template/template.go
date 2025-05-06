package template

import (
	"bytes"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/utils"
	"html/template"
	"os"
)

func RenderHTMLTemplate(path string, data any) (string, error) {
	path, err := utils.GetPathFromProjectRoot(path)
	if err != nil {
		return "", err
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	tmpl, err := template.New("template").Parse(string(content))
	if err != nil {
		return "", err
	}

	var buffer bytes.Buffer
	if err = tmpl.Execute(&buffer, data); err != nil {
		return "", err
	}

	return buffer.String(), nil
}
