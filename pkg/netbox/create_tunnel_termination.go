package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_termination"
)

func (c *Client) CreateTunnelTermination(
	x context.Context,
	t *tunnel.Tunnel,
	terminationType string,
	terminationIdentifier int64,
	role string,
) (*tunnel_termination.Termination, error) {
	q := netbox.NewWritableTunnelTerminationRequest(
		terminationType,
		t.Identifier,
	)
	q.SetTerminationId(terminationIdentifier)
	q.SetRole(netbox.BulkTunnelTerminationRequestRole(role))
	result, _, e := c.client.VpnAPI.VpnTunnelTerminationsCreate(x).WritableTunnelTerminationRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return tunnel_termination.New(result), nil
}
