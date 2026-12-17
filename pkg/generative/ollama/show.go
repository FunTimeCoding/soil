package ollama

import (
	"context"
	"github.com/ollama/ollama/api"
)

func (c *Client) Show(x context.Context, model string) (*api.ShowResponse, error) {
	return c.client.Show(x, &api.ShowRequest{Model: model})
}
