package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel"
)

func (c *Client) Tunnel(
	x context.Context,
	n string,
) (*tunnel.Tunnel, error) {
	listed, _, e := c.client.VpnAPI.VpnTunnelsList(x).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		tunnel.NewSlice(listed.Results),
		n,
		func(v *tunnel.Tunnel) string { return v.Name },
		constant.TunnelKind,
	)
}
