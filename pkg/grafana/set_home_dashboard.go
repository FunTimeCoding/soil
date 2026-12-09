package grafana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/grafana/refusal"
	"github.com/grafana/grafana-openapi-client-go/client/org"
	"github.com/grafana/grafana-openapi-client-go/models"
)

func (c *Client) SetHomeDashboard(
	x context.Context,
	identifier string,
) error {
	r, e := c.client.Org.PatchOrgPreferencesWithParams(
		org.NewPatchOrgPreferencesParamsWithContext(x).WithBody(
			&models.PatchPrefsCmd{HomeDashboardUID: identifier},
		),
	)

	if e != nil {
		return refusal.Classify(e)
	}

	if r.Payload == nil {
		return unexpected.Format(
			"grafana set the home dashboard without answer: %s",
			identifier,
		)
	}

	return nil
}
