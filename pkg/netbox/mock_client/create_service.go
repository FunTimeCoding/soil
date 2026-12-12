package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/service"
	"github.com/funtimecoding/soil/pkg/netbox/service_request"
)

func (c *Client) CreateService(
	_ context.Context,
	r *service_request.Request,
) (*service.Service, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	v := netbox.NewServiceWithDefaults()
	v.Id = c.nextIdentifier()
	v.ParentObjectType = r.ParentType
	v.ParentObjectId = r.ParentIdentifier
	v.Name = r.Name
	setProtocol(v, r.Protocol)
	v.Ports = r.Ports
	v.SetDescription(r.Description)
	c.assignAddresses(v, r.Addresses)
	setOverride(v, r.DomainNameOverride)
	result := c.buildService(v)
	c.services = append(c.services, result)
	c.record("CreateService", r.Name)

	return result, nil
}
