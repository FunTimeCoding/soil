package ollama

import (
	"context"
	"github.com/ollama/ollama/api"
)

func (c *Client) List(x context.Context) ([]api.ListModelResponse, error) {
	r, e := c.client.List(x)

	if e != nil {
		return nil, e
	}

	return r.Models, nil
}
