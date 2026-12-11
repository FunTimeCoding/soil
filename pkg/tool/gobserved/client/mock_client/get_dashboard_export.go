package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) GetDashboardExport(
	_ context.Context,
	instance string,
	identifier string,
) (*client.Export, error) {
	c.Instances = append(c.Instances, instance)
	c.Asked = append(c.Asked, identifier)

	if c.Failure != nil {
		return nil, c.Failure
	}

	result := c.Exported

	if result.Dropped == nil {
		result.Dropped = []string{}
	}

	return &result, nil
}
