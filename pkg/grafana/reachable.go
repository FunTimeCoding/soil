package grafana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/grafana/refusal"
	"github.com/grafana/grafana-openapi-client-go/client/search"
)

func (c *Client) Reachable(x context.Context) error {
	r, e := c.client.Search.Search(
		search.NewSearchParamsWithContext(x).WithLimit(new(int64(1))),
	)

	if e != nil {
		return refusal.Classify(e)
	}

	if r == nil {
		return unexpected.Format("grafana search without answer")
	}

	return nil
}
