package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetDashboardQueries(
	x context.Context,
	identifier string,
) ([]client.PanelQuery, error) {
	r, e := c.client.GetDashboardQueriesWithResponse(x, identifier)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("dashboard queries", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
