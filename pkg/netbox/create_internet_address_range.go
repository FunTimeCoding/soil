package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_range"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CreateInternetAddressRange(
	x context.Context,
	start string,
	end string,
	status string,
	description string,
) (*internet_address_range.Range, error) {
	q := netbox.NewWritableIPRangeRequest(start, end)

	if status != "" {
		q.SetStatus(netbox.PatchedWritableIPRangeRequestStatus(status))
	}

	if description != "" {
		q.SetDescription(description)
	}

	result, _, e := c.client.IpamAPI.IpamIpRangesCreate(x).WritableIPRangeRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return internet_address_range.New(result), nil
}
