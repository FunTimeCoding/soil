package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/custom_link"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CustomLinks(x context.Context) ([]*custom_link.Link, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.CustomLink, bool, error) {
			result, _, f := c.client.ExtrasAPI.ExtrasCustomLinksList(x).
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

	return custom_link.NewSlice(rows), nil
}
