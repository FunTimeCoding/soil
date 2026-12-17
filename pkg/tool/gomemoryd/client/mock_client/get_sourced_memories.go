package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/generated/client"
)

func (c *Client) GetSourcedMemories(
	x context.Context,
	_ *client.GetSourcedMemoriesParams,
) ([]client.SourcedMemory, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	if c.Failure != nil {
		return nil, c.Failure
	}

	return []client.SourcedMemory{}, nil
}
