package hetzner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/hetzner/zone"
)

func (c *Client) Zones(x context.Context) []*zone.Zone {
	result, e := c.client.Zone.All(x)
	errors.PanicOnError(e)

	return zone.NewSlice(result)
}
