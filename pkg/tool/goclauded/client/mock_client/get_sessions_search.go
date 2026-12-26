package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
)

func (c *Client) GetSessionsSearch(
	_ context.Context,
	p *client.GetSessionsSearchParams,
) (*client.SearchResponse, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Failure != nil {
		return nil, c.Failure
	}

	if r, okay := c.Searches[p.Query]; okay {
		return r, nil
	}

	return &client.SearchResponse{}, nil
}
