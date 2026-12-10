package grafana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/grafana/dashboard"
	"github.com/funtimecoding/soil/pkg/grafana/refusal"
	"github.com/grafana/grafana-openapi-client-go/client/dashboards"
)

func (c *Client) Dashboard(
	x context.Context,
	identifier string,
) (*dashboard.Dashboard, error) {
	r, e := c.client.Dashboards.GetDashboardByUIDWithParams(
		dashboards.NewGetDashboardByUIDParamsWithContext(x).WithUID(identifier),
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	if r.Payload == nil {
		return nil, unexpected.Format(
			"grafana read a dashboard without answer: %s",
			identifier,
		)
	}

	return dashboard.FromFull(r.Payload), nil
}
