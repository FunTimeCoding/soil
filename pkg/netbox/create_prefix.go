package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/prefix"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) CreatePrefix(
	x context.Context,
	cidr string,
	s *site.Site,
	description string,
) (*prefix.Prefix, error) {
	q := netbox.NewWritablePrefixRequest(cidr)
	q.SetStatus(netbox.PATCHEDWRITABLEPREFIXREQUESTSTATUS_ACTIVE)

	if s != nil {
		q.SetScopeType("dcim.site")
		q.SetScopeId(s.Identifier)
	}

	if description != "" {
		q.SetDescription(description)
	}

	result, _, e := c.client.IpamAPI.IpamPrefixesCreate(x).WritablePrefixRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return prefix.New(result), nil
}
