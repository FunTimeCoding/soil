package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/ollama/ollama/api"
)

func (c *Client) MustShow(x context.Context, model string) *api.ShowResponse {
	result, e := c.Show(x, model)
	errors.PanicOnError(e)

	return result
}
