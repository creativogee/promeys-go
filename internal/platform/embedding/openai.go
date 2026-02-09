package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	defaultModel       = "text-embedding-3-small"
	defaultDimensions  = 1536
	openAIBaseURL      = "https://api.openai.com/v1"
	maxRetries         = 3
	initialBackoff     = 500 * time.Millisecond
)

// OpenAI implements Provider using OpenAI Embeddings API.
type OpenAI struct {
	apiKey     string
	model      string
	dimensions int
	httpClient *http.Client
}

// NewOpenAI creates an OpenAI embedding client.
func NewOpenAI(apiKey, model string) *OpenAI {
	if strings.TrimSpace(model) == "" {
		model = defaultModel
	}
	return &OpenAI{
		apiKey:     apiKey,
		model:      model,
		dimensions: defaultDimensions,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
}

func (o *OpenAI) Dimensions() int {
	return o.dimensions
}

func (o *OpenAI) Enabled() bool {
	return o.apiKey != ""
}

func (o *OpenAI) Embed(ctx context.Context, text string) ([]float32, error) {
	text = strings.TrimSpace(text)
	if text == "" || !o.Enabled() {
		return nil, nil
	}
	batch, err := o.embedRequest(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	if len(batch) == 0 || len(batch[0]) == 0 {
		return nil, nil
	}
	return batch[0], nil
}

func (o *OpenAI) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	if !o.Enabled() || len(texts) == 0 {
		return make([][]float32, len(texts)), nil
	}
	return o.embedRequest(ctx, texts)
}

type embedRequestBody struct {
	Model          string `json:"model"`
	Input          any    `json:"input"` // string or []string
	Dimensions     int    `json:"dimensions,omitempty"`
	EncodingFormat string `json:"encoding_format,omitempty"`
}

type embedResponseBody struct {
	Data []struct {
		Embedding []float64 `json:"embedding"`
		Index     int       `json:"index"`
	} `json:"data"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
}

func (o *OpenAI) embedRequest(ctx context.Context, inputs []string) ([][]float32, error) {
	body := embedRequestBody{
		Model:          o.model,
		Input:          inputs,
		Dimensions:     o.dimensions,
		EncodingFormat: "float",
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal embed request: %w", err)
	}

	var lastErr error
	backoff := initialBackoff
	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
			backoff *= 2
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, openAIBaseURL+"/embeddings", bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+o.apiKey)

		resp, err := o.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		b, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("openai embeddings: status %d", resp.StatusCode)
			continue
		}

		var out embedResponseBody
		if err := json.Unmarshal(b, &out); err != nil {
			return nil, fmt.Errorf("decode embed response: %w", err)
		}
		if out.Error != nil {
			return nil, fmt.Errorf("openai embeddings: %s", out.Error.Message)
		}

		vecs := make([][]float32, len(inputs))
		for _, d := range out.Data {
			if d.Index < 0 || d.Index >= len(vecs) {
				continue
			}
			v := make([]float32, len(d.Embedding))
			for i, x := range d.Embedding {
				v[i] = float32(x)
			}
			vecs[d.Index] = v
		}
		return vecs, nil
	}
	if lastErr != nil {
		return nil, fmt.Errorf("openai embeddings after retries: %w", lastErr)
	}
	return nil, fmt.Errorf("openai embeddings: exhausted retries")
}
