package mock_client

import (
	"context"
	"github.com/prometheus/alertmanager/api/v2/models"
)

func (c *Client) Receivers(x context.Context) ([]*models.Receiver, error) {
	return nil, c.failure
}
