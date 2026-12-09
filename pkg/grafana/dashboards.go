package grafana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/dashboard"
	"github.com/funtimecoding/soil/pkg/grafana/refusal"
	"github.com/grafana/grafana-openapi-client-go/client/search"
)

func (c *Client) Dashboards(x context.Context) ([]*dashboard.Dashboard, error) {
	r, e := c.client.Search.Search(
		search.NewSearchParamsWithContext(x).WithType(
			new(constant.DashboardType),
		).WithLimit(new(int64(constant.SearchLimit))),
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return dashboard.NewSlice(r.Payload), nil
}
