package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/prefix"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Prefixes(x context.Context) ([]*prefix.Prefix, error) {
	if len(c.cache.Prefixes) != 0 {
		return c.cache.Prefixes, nil
	}

	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.Prefix, bool, error) {
			result, _, f := c.client.IpamAPI.IpamPrefixesList(x).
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

	c.cache.Prefixes = prefix.NewSlice(rows)

	return c.cache.Prefixes, nil
}
