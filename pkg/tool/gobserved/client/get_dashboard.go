package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetDashboard(
	x context.Context,
	instance string,
	identifier string,
) (*client.DashboardDetail, error) {
	r, e := c.client.GetDashboardWithResponse(
		x,
		identifier,
		&client.GetDashboardParams{Instance: instanceParameter(instance)},
	)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("dashboard", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
