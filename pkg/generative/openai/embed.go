package openai

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/openai/refusal"
	"github.com/openai/openai-go/v4"
)

func (c *Client) Embed(
	x context.Context,
	v []string,
) ([][]float32, error) {
	response, e := c.client.Embeddings.New(
		x,
		openai.EmbeddingNewParams{
			Model: c.model,
			Input: openai.EmbeddingNewParamsInputUnion{
				OfArrayOfStrings: v,
			},
			EncodingFormat: openai.EmbeddingNewParamsEncodingFormatFloat,
		},
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	result := make([][]float32, len(response.Data))

	for _, d := range response.Data {
		vector := make([]float32, len(d.Embedding.OfFloatArray))

		for i, value := range d.Embedding.OfFloatArray {
			vector[i] = float32(value)
		}

		result[d.Index] = vector
	}

	return result, nil
}
