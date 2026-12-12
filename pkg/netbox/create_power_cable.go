package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cable"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/power_outlet"
	"github.com/funtimecoding/soil/pkg/netbox/power_port"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CreatePowerCable(
	x context.Context,
	o *power_outlet.Outlet,
	p *power_port.Port,
) (*cable.Cable, error) {
	q := netbox.NewWritableCableRequest()
	q.SetATerminations(
		[]netbox.GenericObjectRequest{
			*netbox.NewGenericObjectRequest(
				o.Identifier,
				constant.PowerOutletAddress,
			),
		},
	)
	q.SetBTerminations(
		[]netbox.GenericObjectRequest{
			*netbox.NewGenericObjectRequest(
				p.Identifier,
				constant.PowerPortAddress,
			),
		},
	)
	q.SetStatus(netbox.BULKCABLEREQUESTSTATUS_CONNECTED)
	result, _, e := c.client.DcimAPI.DcimCablesCreate(x).WritableCableRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return cable.New(result), nil
}
