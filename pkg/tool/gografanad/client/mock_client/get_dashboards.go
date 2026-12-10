package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/generated/client"
	"slices"
)

func (c *Client) GetDashboards(context.Context) ([]client.Dashboard, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return slices.Clone(c.Dashboards), nil
}
