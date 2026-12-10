package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/dashboard"
	"github.com/grafana/grafana-openapi-client-go/models"
	"maps"
	"slices"
)

func (c *Client) Dashboards(context.Context) ([]*dashboard.Dashboard, error) {
	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	var result []*dashboard.Dashboard

	for _, identifier := range slices.Sorted(maps.Keys(c.dashboards)) {
		title, _ := c.dashboards[identifier][constant.TitleKey].(string)
		tags := listed(c.dashboards[identifier][constant.TagsKey])
		result = append(
			result,
			dashboard.New(
				&models.Hit{UID: identifier, Title: title, Tags: tags},
			),
		)
	}

	return result, nil
}
