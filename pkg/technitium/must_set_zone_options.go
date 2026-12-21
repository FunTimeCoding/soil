package technitium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/technitium/response"
)

func (c *Client) MustSetZoneOptions(x context.Context, o *response.ZoneOptions) {
	errors.Panic(c.SetZoneOptions(x, o))
}
