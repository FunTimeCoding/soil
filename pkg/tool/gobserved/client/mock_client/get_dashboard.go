package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) GetDashboard(
	_ context.Context,
	instance string,
	identifier string,
) (*client.DashboardDetail, error) {
	c.Instances = append(c.Instances, instance)
	c.Asked = append(c.Asked, identifier)

	if c.Failure != nil {
		return nil, c.Failure
	}

	return &client.DashboardDetail{Identifier: identifier}, nil
}
