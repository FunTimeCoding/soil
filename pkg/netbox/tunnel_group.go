package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_group"
)

func (c *Client) TunnelGroup(
	x context.Context,
	n string,
) (*tunnel_group.Group, error) {
	listed, _, e := c.client.VpnAPI.VpnTunnelGroupsList(x).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		tunnel_group.NewSlice(listed.Results),
		n,
		func(v *tunnel_group.Group) string { return v.Name },
		constant.TunnelGroupKind,
	)
}
