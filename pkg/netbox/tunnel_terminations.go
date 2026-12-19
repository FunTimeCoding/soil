package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_termination"
)

func (c *Client) TunnelTerminations(x context.Context) ([]*tunnel_termination.Termination, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.TunnelTermination, bool, error) {
			result, _, f := c.client.VpnAPI.VpnTunnelTerminationsList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	terminations := make([]*tunnel_termination.Termination, 0, len(rows))

	for _, t := range rows {
		terminations = append(terminations, tunnel_termination.New(&t))
	}

	return terminations, nil
}
