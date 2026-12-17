package mock_client

import (
	"context"
	"github.com/ollama/ollama/api"
)

func (c *Client) Running(x context.Context) ([]api.ProcessModelResponse, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.Processes, nil
}
