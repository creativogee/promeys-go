package push

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// ExpoProvider implements Provider for Expo Push Service.
type ExpoProvider struct {
	client      *http.Client
	accessToken string
}

// NewExpoProvider creates a new Expo push provider.
func NewExpoProvider(accessToken string) *ExpoProvider {
	return &ExpoProvider{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		accessToken: accessToken,
	}
}

// Name returns the provider identifier.
func (p *ExpoProvider) Name() string {
	return "expo"
}

// expoMessage is the payload format for Expo Push API.
type expoMessage struct {
	To       []string               `json:"to"`
	Title    string                 `json:"title,omitempty"`
	Body     string                 `json:"body,omitempty"`
	Data     map[string]interface{} `json:"data,omitempty"`
	Priority string                 `json:"priority,omitempty"`
	Sound    string                 `json:"sound,omitempty"`
	Badge    int                    `json:"badge,omitempty"`
}

// expoResponse represents the Expo Push API response.
type expoResponse struct {
	Data []struct {
		Status  string `json:"status"`
		ID      string `json:"id,omitempty"`
		Message string `json:"message,omitempty"`
		Details struct {
			Error string `json:"error,omitempty"`
		} `json:"details,omitempty"`
	} `json:"data"`
	Errors []struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"errors,omitempty"`
}

// Send sends a push notification via Expo Push Service.
// Expo supports batching up to 100 tokens per request.
func (p *ExpoProvider) Send(ctx context.Context, message *Message, tokens []string) ([]string, []error) {
	if len(tokens) == 0 {
		return nil, nil
	}

	var delivered []string
	var errs []error

	// Expo has a limit of 100 tokens per request
	const batchSize = 100
	for i := 0; i < len(tokens); i += batchSize {
		end := i + batchSize
		if end > len(tokens) {
			end = len(tokens)
		}
		batch := tokens[i:end]

		d, e := p.sendBatch(ctx, message, batch)
		delivered = append(delivered, d...)
		errs = append(errs, e...)
	}

	return delivered, errs
}

func (p *ExpoProvider) sendBatch(ctx context.Context, message *Message, tokens []string) ([]string, []error) {
	payload := expoMessage{
		To:    tokens,
		Title: message.Title,
		Body:  message.Body,
		Data:  message.Data,
	}

	if message.Priority == "high" {
		payload.Priority = "high"
	}
	if message.Sound != "" {
		payload.Sound = message.Sound
	} else {
		payload.Sound = "default"
	}
	if message.Badge > 0 {
		payload.Badge = message.Badge
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, []error{fmt.Errorf("marshal expo payload: %w", err)}
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://exp.host/--/api/v2/push/send", bytes.NewReader(body))
	if err != nil {
		return nil, []error{fmt.Errorf("create expo request: %w", err)}
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Encoding", "gzip, deflate")
	if p.accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+p.accessToken)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, []error{fmt.Errorf("expo request failed: %w", err)}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, []error{fmt.Errorf("expo API error: status %d", resp.StatusCode)}
	}

	var result expoResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, []error{fmt.Errorf("decode expo response: %w", err)}
	}

	var delivered []string
	var errs []error

	for i, item := range result.Data {
		switch item.Status {
		case "ok":
			delivered = append(delivered, tokens[i])
		case "error":
			if item.Details.Error == "DeviceNotRegistered" {
				// Token is invalid/unregistered - should be removed from registry
				errs = append(errs, &InvalidTokenError{Token: tokens[i], Reason: item.Details.Error})
			} else {
				errs = append(errs, fmt.Errorf("token %s: %s", tokens[i], item.Message))
			}
		default:
			errs = append(errs, fmt.Errorf("token %s: unknown status %s", tokens[i], item.Status))
		}
	}

	return delivered, errs
}

// ValidateToken validates an Expo push token format.
// Expo tokens start with "ExponentPushToken[".
func (p *ExpoProvider) ValidateToken(token string) error {
	if token == "" {
		return fmt.Errorf("token is empty")
	}
	// Expo tokens have the format: ExponentPushToken[xxxxxxxxxxxxxxxxxxxxxx]
	if len(token) < 20 || token[:17] != "ExponentPushToken" {
		return fmt.Errorf("invalid expo token format")
	}
	return nil
}

// InvalidTokenError indicates a token is no longer valid and should be removed.
type InvalidTokenError struct {
	Token  string
	Reason string
}

func (e *InvalidTokenError) Error() string {
	return fmt.Sprintf("invalid token %s: %s", e.Token, e.Reason)
}

func (e *InvalidTokenError) IsInvalidToken() bool {
	return true
}
