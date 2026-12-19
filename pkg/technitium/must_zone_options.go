package technitium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/technitium/response"
)

func (c *Client) MustZoneOptions(x context.Context, zone string) *response.ZoneOptions {
	result, e := c.ZoneOptions(x, zone)
	errors.PanicOnError(e)

	return result
}
