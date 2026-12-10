package grafana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/grafana/refusal"
	"github.com/grafana/grafana-openapi-client-go/client/dashboards"
	"github.com/grafana/grafana-openapi-client-go/models"
)

func (c *Client) SaveDashboard(
	x context.Context,
	model any,
	folder string,
) error {
	r, e := c.client.Dashboards.PostDashboardWithParams(
		dashboards.NewPostDashboardParamsWithContext(x).WithBody(
			&models.SaveDashboardCommand{
				Dashboard: model,
				FolderUID: folder,
				Overwrite: true,
			},
		),
	)

	if e != nil {
		return refusal.Classify(e)
	}

	if r.Payload == nil {
		return unexpected.Format("grafana saved a dashboard without answer")
	}

	return nil
}
