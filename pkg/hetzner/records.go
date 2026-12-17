package hetzner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/hetzner/record"
	"github.com/funtimecoding/soil/pkg/hetzner/zone"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func (c *Client) Records(x context.Context, z *zone.Zone) []*record.Record {
	result, e := c.client.Zone.AllRRSetsWithOpts(
		x,
		z.Raw,
		hcloud.ZoneRRSetListOpts{},
	)
	errors.PanicOnError(e)

	return record.NewSlice(result, z)
}
