package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/service"
	"github.com/funtimecoding/soil/pkg/netbox/service_request"
)

func (c *Client) CreateService(
	x context.Context,
	r *service_request.Request,
) (*service.Service, error) {
	if e := checkProtocol(r.Protocol); e != nil {
		return nil, e
	}

	q := netbox.NewWritableServiceRequest(
		r.Name,
		r.ParentIdentifier,
		r.ParentType,
	)
	q.SetProtocol(netbox.BulkServiceRequestProtocol(r.Protocol))
	q.SetPorts(r.Ports)

	if len(r.Addresses) > 0 {
		q.SetIpaddresses(r.Addresses)
	}

	if r.Description != "" {
		q.SetDescription(r.Description)
	}

	if r.DomainNameOverride != "" {
		q.SetCustomFields(domainNameOverride(r.DomainNameOverride))
	}

	result, _, e := c.client.IpamAPI.IpamServicesCreate(
		x,
	).WritableServiceRequest(*q).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return service.New(result), nil
}
