package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/ollama/ollama/api"
)

func (c *Client) MustList(x context.Context) []api.ListModelResponse {
	result, e := c.List(x)
	errors.PanicOnError(e)

	return result
}
