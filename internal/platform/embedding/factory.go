package embedding

import "github.com/promeys/promeys-go/internal/platform/config"

// FromConfig returns an OpenAI provider when embedding is enabled and API key is set; otherwise Noop.
func FromConfig(cfg config.EmbeddingConfig) Provider {
	if !cfg.Enabled || cfg.APIKey == "" {
		return NewNoop()
	}
	model := cfg.Model
	if model == "" {
		model = "text-embedding-3-small"
	}
	return NewOpenAI(cfg.APIKey, model)
}
