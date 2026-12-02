package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
)

func (c *Client) Query(
	_ context.Context,
	_ client.QueryJSONRequestBody,
) (*client.Execution, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.Execution, nil
}
