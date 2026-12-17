package mock_client

import (
	"context"
	"github.com/ollama/ollama/api"
)

func (c *Client) Show(x context.Context, _ string) (*api.ShowResponse, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.Shown, nil
}
