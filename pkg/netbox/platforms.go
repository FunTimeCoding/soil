package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/platform"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Platforms(x context.Context) ([]*platform.Platform, error) {
	result, _, e := c.client.DcimAPI.DcimPlatformsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return platform.NewSlice(result.Results), nil
}
