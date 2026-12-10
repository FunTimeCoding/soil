package grafana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/grafana/refusal"
	"github.com/grafana/grafana-openapi-client-go/client/org"
)

func (c *Client) HomeDashboard(x context.Context) (string, error) {
	r, e := c.client.Org.GetOrgPreferencesWithParams(
		org.NewGetOrgPreferencesParamsWithContext(x),
	)

	if e != nil {
		return "", refusal.Classify(e)
	}

	if r.Payload == nil {
		return "", unexpected.Format(
			"grafana answered no organisation preferences",
		)
	}

	return r.Payload.HomeDashboardUID, nil
}
