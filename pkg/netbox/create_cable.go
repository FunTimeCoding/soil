package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cable"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CreateCable(
	x context.Context,
	a *network.Interface,
	b *network.Interface,
) (*cable.Cable, error) {
	q := netbox.NewWritableCableRequest()
	q.SetATerminations(
		[]netbox.GenericObjectRequest{
			*netbox.NewGenericObjectRequest(
				a.Identifier,
				constant.InterfaceAddress,
			),
		},
	)
	q.SetBTerminations(
		[]netbox.GenericObjectRequest{
			*netbox.NewGenericObjectRequest(
				b.Identifier,
				constant.InterfaceAddress,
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
