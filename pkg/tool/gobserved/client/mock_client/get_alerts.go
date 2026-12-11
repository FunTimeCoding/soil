package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) GetAlerts(
	_ context.Context,
	_ *client.GetAlertsParams,
) (*client.AlertResult, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	result := c.Alerts

	return &result, nil
}
