package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetDashboardExport(
	x context.Context,
	identifier string,
) (*client.Export, error) {
	r, e := c.client.GetDashboardExportWithResponse(x, identifier)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("dashboard export", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
