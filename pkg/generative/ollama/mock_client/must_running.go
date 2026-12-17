package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/ollama/ollama/api"
)

func (c *Client) MustRunning(x context.Context) []api.ProcessModelResponse {
	result, e := c.Running(x)
	errors.PanicOnError(e)

	return result
}
