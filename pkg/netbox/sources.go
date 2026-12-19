package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/source"
)

func (c *Client) Sources(x context.Context) ([]*source.Source, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.DataSource, bool, error) {
			result, _, f := c.client.CoreAPI.CoreDataSourcesList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return source.NewSlice(rows), nil
}
