package notification

import (
	"fmt"

	"github.com/cbroglie/mustache"
)

// RenderEmail renders subject and body with Mustache (in_app, push plaintext, and email after loading template from DB).
func RenderEmail(subjectTemplate, bodyTemplate string, metadata map[string]interface{}) (subject, body string, err error) {
	if metadata == nil {
		metadata = map[string]interface{}{}
	}
	body, err = mustache.Render(bodyTemplate, metadata)
	if err != nil {
		return "", "", fmt.Errorf("render body: %w", err)
	}
	subject, err = mustache.Render(subjectTemplate, metadata)
	if err != nil {
		return "", "", fmt.Errorf("render subject: %w", err)
	}
	return subject, body, nil
}
