package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/refusal"
	"github.com/prometheus/alertmanager/api/v2/client/alertgroup"
	"github.com/prometheus/alertmanager/api/v2/models"
)

func (c *Client) Groups(x context.Context) (models.AlertGroups, error) {
	response, e := c.client.Alertgroup.GetAlertGroups(
		alertgroup.NewGetAlertGroupsParamsWithContext(x),
		nil,
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return response.GetPayload(), nil
}
