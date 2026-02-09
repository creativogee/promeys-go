// Package embedding provides text embedding generation for hybrid search (pgvector).
package embedding

import "context"

// Provider generates vector embeddings for text.
type Provider interface {
	// Embed returns an embedding for the given text, or nil when disabled / empty input.
	Embed(ctx context.Context, text string) ([]float32, error)
	// EmbedBatch returns embeddings in the same order as texts.
	EmbedBatch(ctx context.Context, texts []string) ([][]float32, error)
	// Dimensions returns the vector size (e.g. 1536 for text-embedding-3-small).
	Dimensions() int
	// Enabled is true when the provider will call an external API.
	Enabled() bool
}
