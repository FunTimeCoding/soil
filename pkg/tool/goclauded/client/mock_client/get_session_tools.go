package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
)

func (c *Client) GetSessionTools(
	_ context.Context,
	identifier string,
) (*client.ToolsResponse, error) {
	return &client.ToolsResponse{
		Calls: c.ToolCalls[identifier],
		Total: len(c.ToolCalls[identifier]),
	}, c.Failure
}
