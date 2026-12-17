package ollama

import (
	"context"
	"github.com/ollama/ollama/api"
)

func (c *Client) Running(x context.Context) ([]api.ProcessModelResponse, error) {
	r, e := c.client.ListRunning(x)

	if e != nil {
		return nil, e
	}

	return r.Models, nil
}
