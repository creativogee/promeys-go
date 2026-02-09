package sms

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// TermiiProvider implements SMS delivery via Termii API.
type TermiiProvider struct {
	apiKey   string
	senderID string
	baseURL  string
	client   *http.Client
}

// NewTermiiProvider creates a new Termii SMS provider.
func NewTermiiProvider(apiKey, senderID, baseURL string) *TermiiProvider {
	if baseURL == "" {
		baseURL = "https://api.ng.termii.com"
	}
	return &TermiiProvider{
		apiKey:   apiKey,
		senderID: senderID,
		baseURL:  baseURL,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Name returns the provider identifier.
func (p *TermiiProvider) Name() string {
	return "termii"
}

// termiiSendRequest represents the Termii send SMS request.
type termiiSendRequest struct {
	To      string `json:"to"`
	From    string `json:"from"`
	SMS     string `json:"sms"`
	Type    string `json:"type"`
	Channel string `json:"channel"`
	APIKey  string `json:"api_key"`
}

// termiiSendResponse represents the Termii send SMS response.
type termiiSendResponse struct {
	Message string `json:"message"`
	Code    string `json:"code"`
	Balance int    `json:"balance"`
	User    string `json:"user"`
}

// termiiOTPRequest represents the Termii OTP request.
type termiiOTPRequest struct {
	APIKey      string `json:"api_key"`
	MessageType string `json:"message_type"`
	To          string `json:"to"`
	From        string `json:"from"`
	Channel     string `json:"channel"`
	PinAttempts int    `json:"pin_attempts"`
	PinTimeToLive int  `json:"pin_time_to_live"`
	PinLength   int    `json:"pin_length"`
	PinPlaceholder string `json:"pin_placeholder"`
	MessageText string `json:"message_text"`
}

// termiiOTPResponse represents the Termii OTP response.
type termiiOTPResponse struct {
	PinID    string `json:"pinId"`
	To       string `json:"to"`
	SmsStatus string `json:"smsStatus"`
}

// termiiVerifyOTPRequest represents the Termii verify OTP request.
type termiiVerifyOTPRequest struct {
	APIKey string `json:"api_key"`
	PinID  string `json:"pin_id"`
	Pin    string `json:"pin"`
}

// termiiVerifyOTPResponse represents the Termii verify OTP response.
type termiiVerifyOTPResponse struct {
	PinID    string `json:"pinId"`
	Verified string `json:"verified"`
	MSISDN   string `json:"msisdn"`
}

// termiiError represents a Termii API error.
type termiiError struct {
	Message string `json:"message"`
}

// Error implements the error interface.
func (e termiiError) Error() string {
	return fmt.Sprintf("termii error: %s", e.Message)
}

// Send sends an SMS via Termii API.
func (p *TermiiProvider) Send(ctx context.Context, message *Message) error {
	if p.apiKey == "" {
		return fmt.Errorf("termii api key not configured")
	}

	from := message.From
	if from == "" {
		from = p.senderID
	}

	msgType := message.Type
	if msgType == "" {
		msgType = "plain"
	}

	channel := message.Channel
	if channel == "" {
		channel = "generic"
	}

	reqBody := termiiSendRequest{
		To:      message.To,
		From:    from,
		SMS:     message.Text,
		Type:    msgType,
		Channel: channel,
		APIKey:  p.apiKey,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/api/sms/send", bytes.NewReader(jsonBody))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var termiiErr termiiError
		if err := json.NewDecoder(resp.Body).Decode(&termiiErr); err != nil {
			return fmt.Errorf("termii api error (status %d): %w", resp.StatusCode, err)
		}
		return termiiErr
	}

	var result termiiSendResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}

	// Check for Termii-level errors (they return 200 with error messages)
	if result.Code != "" && result.Code != "ok" {
		return fmt.Errorf("termii send failed: %s (code: %s)", result.Message, result.Code)
	}

	return nil
}

// SendOTP sends an OTP via Termii's dedicated OTP endpoint.
func (p *TermiiProvider) SendOTP(ctx context.Context, message *Message) error {
	if p.apiKey == "" {
		return fmt.Errorf("termii api key not configured")
	}

	from := message.From
	if from == "" {
		from = p.senderID
	}

	// Termii OTP request uses pin_placeholder in message_text
	// e.g., "Your verification code is <pin>"
	reqBody := termiiOTPRequest{
		APIKey:         p.apiKey,
		MessageType:    "NUMERIC",
		To:             message.To,
		From:           from,
		Channel:        "generic",
		PinAttempts:    3,
		PinTimeToLive:  10, // minutes
		PinLength:      6,
		PinPlaceholder: "<pin>",
		MessageText:    message.Text,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/api/sms/otp/send", bytes.NewReader(jsonBody))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var termiiErr termiiError
		if err := json.NewDecoder(resp.Body).Decode(&termiiErr); err != nil {
			return fmt.Errorf("termii api error (status %d): %w", resp.StatusCode, err)
		}
		return termiiErr
	}

	var result termiiOTPResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}

	return nil
}
