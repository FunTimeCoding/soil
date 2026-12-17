package mock_client

import (
	"context"
	"github.com/ollama/ollama/api"
)

func (c *Client) List(x context.Context) ([]api.ListModelResponse, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.Models, nil
}
