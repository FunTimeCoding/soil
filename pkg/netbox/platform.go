package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/platform"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Platform(
	x context.Context,
	n string,
) (*platform.Platform, error) {
	listed, _, e := c.client.DcimAPI.DcimPlatformsList(x).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		platform.NewSlice(listed.Results),
		n,
		func(v *platform.Platform) string { return v.Name },
		constant.PlatformKind,
	)
}
