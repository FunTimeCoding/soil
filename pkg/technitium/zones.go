package technitium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/technitium/response"
	"github.com/funtimecoding/soil/pkg/technitium/zone"
)

func (c *Client) Zones(x context.Context) ([]*zone.Zone, error) {
	var result response.Zones

	return result.Zones, c.get(x, "/zones/list", &result)
}
