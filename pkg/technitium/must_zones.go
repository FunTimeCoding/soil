package technitium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/technitium/zone"
)

func (c *Client) MustZones(x context.Context) []*zone.Zone {
	result, e := c.Zones(x)
	errors.Panic(e)

	return result
}
