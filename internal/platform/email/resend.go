package email

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const resendAPIBaseURL = "https://api.resend.com"

// ResendProvider implements email delivery via Resend API.
type ResendProvider struct {
	apiKey     string
	defaultFrom string
	client     *http.Client
}

// NewResendProvider creates a new Resend email provider.
func NewResendProvider(apiKey, from string) *ResendProvider {
	return &ResendProvider{
		apiKey:      apiKey,
		defaultFrom: from,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Name returns the provider identifier.
func (p *ResendProvider) Name() string {
	return "resend"
}

// resendRequest represents the Resend API request body.
type resendRequest struct {
	From        string   `json:"from"`
	To          []string `json:"to"`
	Cc          []string `json:"cc,omitempty"`
	Bcc         []string `json:"bcc,omitempty"`
	Subject     string   `json:"subject"`
	Text        string   `json:"text,omitempty"`
	HTML        string   `json:"html,omitempty"`
	ReplyTo     string   `json:"reply_to,omitempty"`
	Attachments []attachment `json:"attachments,omitempty"`
}

// attachment represents a Resend attachment.
type attachment struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type,omitempty"`
	Content     string `json:"content"` // base64 encoded
}

// resendResponse represents the Resend API response.
type resendResponse struct {
	ID      string `json:"id"`
	Message string `json:"message,omitempty"`
}

// resendError represents a Resend API error response.
type resendError struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
	Name       string `json:"name"`
}

// Error implements the error interface.
func (e resendError) Error() string {
	return fmt.Sprintf("resend error %d: %s (%s)", e.StatusCode, e.Message, e.Name)
}

// Send sends an email via Resend API.
func (p *ResendProvider) Send(ctx context.Context, message *Message) error {
	if p.apiKey == "" {
		return fmt.Errorf("resend api key not configured")
	}

	// Build recipient list
	toList := []string{message.To}

	// Determine sender
	from := message.From
	if from == "" {
		from = p.defaultFrom
	}

	// Build attachments
	var attachments []attachment
	if len(message.Attachments) > 0 {
		attachments = make([]attachment, len(message.Attachments))
		for i, att := range message.Attachments {
			attachments[i] = attachment{
				Filename:    att.Filename,
				ContentType: att.ContentType,
				Content:     string(att.Content), // Resend handles base64 encoding
			}
		}
	}

	reqBody := resendRequest{
		From:        from,
		To:          toList,
		Cc:          message.Cc,
		Bcc:         message.Bcc,
		Subject:     message.Subject,
		Text:        message.Text,
		HTML:        message.HTML,
		ReplyTo:     message.ReplyTo,
		Attachments: attachments,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, resendAPIBaseURL+"/emails", bytes.NewReader(jsonBody))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var resendErr resendError
		if err := json.NewDecoder(resp.Body).Decode(&resendErr); err != nil {
			return fmt.Errorf("resend api error (status %d): %w", resp.StatusCode, err)
		}
		return resendErr
	}

	var result resendResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}

	return nil
}
