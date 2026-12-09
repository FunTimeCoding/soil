package grafana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/grafana/refusal"
	"github.com/grafana/grafana-openapi-client-go/client/dashboards"
)

func (c *Client) DeleteDashboard(
	x context.Context,
	identifier string,
) error {
	r, e := c.client.Dashboards.DeleteDashboardByUIDWithParams(
		dashboards.NewDeleteDashboardByUIDParamsWithContext(x).WithUID(
			identifier,
		),
	)

	if e != nil {
		return refusal.Classify(e)
	}

	if r.Payload == nil {
		return unexpected.Format(
			"grafana deleted a dashboard without answer: %s",
			identifier,
		)
	}

	return nil
}
