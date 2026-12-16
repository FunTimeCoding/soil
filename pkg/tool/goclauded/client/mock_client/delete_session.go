package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
)

func (c *Client) DeleteSession(
	_ context.Context,
	_ string,
	_ *client.DeleteSessionParams,
) (*client.DeletionResult, error) {
	return &client.DeletionResult{}, c.Failure
}
