package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/platform"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CreatePlatform(
	x context.Context,
	name string,
) (*platform.Platform, error) {
	q := netbox.NewWritablePlatformRequest(name, slug(name))
	result, _, e := c.client.DcimAPI.DcimPlatformsCreate(x).WritablePlatformRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return platform.New(result), nil
}
