package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/lease_filter"
)

func (c *Client) ListLeases(
	_ context.Context,
	f *lease_filter.Filter,
) ([]client.Lease, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	s := f.Criteria()
	var result []client.Lease

	for _, v := range c.LeaseList {
		claimed := v.HostKind != nil && *v.HostKind != ""

		if s.Unclaimed && claimed {
			continue
		}

		if s.Host != nil && (v.HostName == nil || *v.HostName != *s.Host) {
			continue
		}

		result = append(result, v)
	}

	return result, nil
}
