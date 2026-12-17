package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustEmbedding(
	x context.Context,
	model string,
	p string,
) []float64 {
	result, e := c.Embedding(x, model, p)
	errors.PanicOnError(e)

	return result
}
