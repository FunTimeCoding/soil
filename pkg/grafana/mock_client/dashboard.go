package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/dashboard"
	"github.com/grafana/grafana-openapi-client-go/models"
)

func (c *Client) Dashboard(
	_ context.Context,
	identifier string,
) (*dashboard.Dashboard, error) {
	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	model, okay := c.dashboards[identifier]

	if !okay {
		return nil, not_found.New(constant.DashboardKind, identifier)
	}

	return dashboard.FromFull(
		&models.DashboardFullWithMeta{
			Dashboard: model,
			Meta: &models.DashboardMeta{
				Version:   1,
				UpdatedBy: c.editors[identifier],
			},
		},
	), nil
}
