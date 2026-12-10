package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/grafana/grafana-openapi-client-go/models"
)

func (c *Client) Home(context.Context) (*models.GetHomeDashboardResponse, error) {
	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	return &models.GetHomeDashboardResponse{
		Dashboard: map[string]any{constant.IdentifierKey: c.home},
	}, nil
}
