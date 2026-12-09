package grafana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/grafana/refusal"
	"github.com/grafana/grafana-openapi-client-go/client/search"
	"github.com/grafana/grafana-openapi-client-go/models"
)

func (c *Client) Search(x context.Context) (models.HitList, error) {
	r, e := c.client.Search.Search(search.NewSearchParamsWithContext(x))

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return r.Payload, nil
}
