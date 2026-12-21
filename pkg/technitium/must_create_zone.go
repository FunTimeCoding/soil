package technitium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustCreateZone(
	x context.Context,
	name string,
	zoneType string,
) string {
	result, e := c.CreateZone(x, name, zoneType)
	errors.Panic(e)

	return result
}
