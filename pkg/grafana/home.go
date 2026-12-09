package grafana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/grafana/refusal"
	"github.com/grafana/grafana-openapi-client-go/client/dashboards"
	"github.com/grafana/grafana-openapi-client-go/models"
)

func (c *Client) Home(x context.Context) (*models.GetHomeDashboardResponse, error) {
	r, e := c.client.Dashboards.GetHomeDashboardWithParams(
		dashboards.NewGetHomeDashboardParamsWithContext(x),
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return r.Payload, nil
}
