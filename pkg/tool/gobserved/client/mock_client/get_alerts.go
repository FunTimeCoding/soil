package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) GetAlerts(
	_ context.Context,
	p *client.GetAlertsParams,
) (*client.AlertResult, error) {
	c.AlertsAsked = append(c.AlertsAsked, *p)

	if c.Failure != nil {
		return nil, c.Failure
	}

	result := c.Alerts

	return &result, nil
}
