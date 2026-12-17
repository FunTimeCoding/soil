package mock_client

import (
	"context"
	"github.com/prometheus/alertmanager/api/v2/models"
)

func (c *Client) Status(x context.Context) (*models.AlertmanagerStatus, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	return &models.AlertmanagerStatus{}, nil
}
