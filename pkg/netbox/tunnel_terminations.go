package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_termination"
)

func (c *Client) TunnelTerminations(x context.Context) ([]*tunnel_termination.Termination, error) {
	result, _, e := c.client.VpnAPI.VpnTunnelTerminationsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	terminations := make(
		[]*tunnel_termination.Termination,
		0,
		len(result.Results),
	)

	for _, t := range result.Results {
		terminations = append(terminations, tunnel_termination.New(&t))
	}

	return terminations, nil
}
