package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/lease_filter"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) ListLeases(
	x context.Context,
	f *lease_filter.Filter,
) ([]client.Lease, error) {
	s := f.Criteria()
	p := &client.ListLeasesParams{Host: s.Host}

	if s.Unclaimed {
		p.Unclaimed = &s.Unclaimed
	}

	r, e := c.client.ListLeasesWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("list leases", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
