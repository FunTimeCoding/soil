package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/generated/client"
)

func (c *Client) PostMemory(
	x context.Context,
	_ client.PostMemoryJSONRequestBody,
) (*client.MemoryResponse, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	if c.Failure != nil {
		return nil, c.Failure
	}

	return &client.MemoryResponse{}, nil
}
