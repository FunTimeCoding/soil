package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
)

func (c *Client) ListLeases(
	_ context.Context,
	place string,
	unclaimed bool,
) ([]client.Lease, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	var result []client.Lease

	for _, v := range c.LeaseList {
		claimed := v.HostKind != nil && *v.HostKind != ""

		if unclaimed && claimed {
			continue
		}

		if place != "" && (v.HostName == nil || *v.HostName != place) {
			continue
		}

		result = append(result, v)
	}

	return result, nil
}
