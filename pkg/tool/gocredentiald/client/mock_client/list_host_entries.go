package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/generated/client"
)

func (c *Client) ListHostEntries(
	_ context.Context,
	host string,
) ([]client.Entry, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	result := c.HostEntries[host]

	if result == nil {
		return []client.Entry{}, nil
	}

	return result, nil
}
