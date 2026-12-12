package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/service"
	"github.com/funtimecoding/soil/pkg/netbox/service_change"
)

func (c *Client) UpdateService(
	x context.Context,
	identifier int64,
	d *service_change.Change,
) (*service.Service, error) {
	q := netbox.NewPatchedWritableServiceRequest()

	if d.Protocol != nil {
		if e := checkProtocol(*d.Protocol); e != nil {
			return nil, e
		}

		q.SetProtocol(netbox.BulkServiceRequestProtocol(*d.Protocol))
	}

	if d.Name != nil {
		q.SetName(*d.Name)
	}

	if d.Ports != nil {
		q.SetPorts(*d.Ports)
	}

	if d.Addresses != nil {
		q.SetIpaddresses(*d.Addresses)
	}

	if d.Description != nil {
		q.SetDescription(*d.Description)
	}

	if d.DomainNameOverride != nil {
		q.SetCustomFields(domainNameOverride(*d.DomainNameOverride))
	}

	result, _, e := c.client.IpamAPI.IpamServicesPartialUpdate(
		x,
		identifier,
	).PatchedWritableServiceRequest(*q).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return service.New(result), nil
}
