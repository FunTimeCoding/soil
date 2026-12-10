package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetDashboards(
	x context.Context,
	instance string,
) ([]client.Dashboard, error) {
	r, e := c.client.GetDashboardsWithResponse(
		x,
		&client.GetDashboardsParams{Instance: instanceParameter(instance)},
	)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("dashboards", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
