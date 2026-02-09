package embedding

import "context"

// Noop is a disabled provider (no API calls).
type Noop struct{}

// NewNoop returns a provider with Enabled() == false.
func NewNoop() *Noop {
	return &Noop{}
}

func (n *Noop) Embed(ctx context.Context, text string) ([]float32, error) {
	return nil, nil
}

func (n *Noop) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, len(texts))
	return out, nil
}

func (n *Noop) Dimensions() int {
	return 1536
}

func (n *Noop) Enabled() bool {
	return false
}
