package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/platform"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/netbox-community/go-netbox/v4"
)

func (c *Client) CreatePlatform(
	x context.Context,
	name string,
) (*platform.Platform, error) {
	q := netbox.NewPlatformRequest(name, slug(name))
	result, _, e := c.client.DcimAPI.DcimPlatformsCreate(x).PlatformRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return platform.New(result), nil
}
