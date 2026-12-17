package mock_client

import (
	"context"
	"github.com/prometheus/alertmanager/api/v2/models"
)

func (c *Client) Groups(x context.Context) (models.AlertGroups, error) {
	return nil, c.failure
}
