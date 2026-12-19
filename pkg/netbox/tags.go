package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tag"
)

func (c *Client) Tags(x context.Context) ([]*tag.Tag, error) {
	if len(c.cache.Tags) != 0 {
		return c.cache.Tags, nil
	}

	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.Tag, bool, error) {
			result, _, f := c.client.ExtrasAPI.ExtrasTagsList(x).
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

	c.cache.Tags = tag.NewSlice(rows)

	return c.cache.Tags, nil
}
