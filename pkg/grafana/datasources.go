package grafana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/grafana/datasource"
	"github.com/funtimecoding/soil/pkg/grafana/refusal"
	"github.com/grafana/grafana-openapi-client-go/client/datasources"
)

func (c *Client) Datasources(x context.Context) ([]*datasource.Datasource, error) {
	r, e := c.client.Datasources.GetDataSourcesWithParams(
		datasources.NewGetDataSourcesParamsWithContext(x),
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return datasource.NewSlice(r.Payload), nil
}
