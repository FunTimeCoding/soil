package mock_client

import (
	"context"
	"github.com/grafana/grafana-openapi-client-go/models"
)

func (c *Client) Home(context.Context) (*models.GetHomeDashboardResponse, error) {
	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return &models.GetHomeDashboardResponse{}, nil
}
