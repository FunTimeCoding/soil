package hetzner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/hetzner/zone"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func (c *Client) DeleteRecord(
	x context.Context,
	z *zone.Zone,
	name string,
	recordType string,
) {
	rrset, _, e := c.client.Zone.GetRRSetByNameAndType(
		x,
		z.Raw,
		name,
		hcloud.ZoneRRSetType(recordType),
	)
	errors.PanicOnError(e)
	_, _, f := c.client.Zone.DeleteRRSet(x, rrset)
	errors.PanicOnError(f)
}
