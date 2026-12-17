package ollama

import (
	"context"
	"github.com/ollama/ollama/api"
)

func (c *Client) Embedding(
	x context.Context,
	model string,
	p string,
) ([]float64, error) {
	r, e := c.client.Embeddings(
		x,
		&api.EmbeddingRequest{Model: model, Prompt: p},
	)

	if e != nil {
		return nil, e
	}

	return r.Embedding, nil
}
