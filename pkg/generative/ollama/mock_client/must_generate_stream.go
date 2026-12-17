package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/ollama/ollama/api"
)

func (c *Client) MustGenerateStream(
	x context.Context,
	r *api.GenerateRequest,
	output chan<- string,
	response *api.GenerateResponse,
) {
	errors.PanicOnError(c.GenerateStream(x, r, output, response))
}
