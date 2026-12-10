package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/source"
)

func (c *Client) Sources(x context.Context) ([]*source.Source, error) {
	result, _, e := c.client.CoreAPI.CoreDataSourcesList(x).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return source.NewSlice(result.Results), nil
}
