package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
)

func (c *Client) GetSessionsCalls(
	_ context.Context,
	_ *client.GetSessionsCallsParams,
) (*client.CallsResponse, error) {
	return &client.CallsResponse{Calls: []client.SessionCall{}}, c.Failure
}
