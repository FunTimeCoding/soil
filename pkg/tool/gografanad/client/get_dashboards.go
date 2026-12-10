package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetDashboards(x context.Context) ([]client.Dashboard, error) {
	r, e := c.client.GetDashboardsWithResponse(x)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("dashboards", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
