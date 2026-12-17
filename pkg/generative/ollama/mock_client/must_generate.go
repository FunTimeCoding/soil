package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/ollama/generate_request"
	"github.com/funtimecoding/soil/pkg/generative/ollama/generate_response"
)

func (c *Client) MustGenerate(
	x context.Context,
	v *generate_request.Request,
) *generate_response.Response {
	result, e := c.Generate(x, v)
	errors.PanicOnError(e)

	return result
}
