package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"slices"
)

func (c *Client) GetDashboards(
	_ context.Context,
	instance string,
) ([]client.Dashboard, error) {
	c.Instances = append(c.Instances, instance)

	if c.Failure != nil {
		return nil, c.Failure
	}

	return slices.Clone(c.Dashboards), nil
}
