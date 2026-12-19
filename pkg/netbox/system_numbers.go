package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/system_number"
)

func (c *Client) SystemNumbers(x context.Context) ([]*system_number.Number, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.ASN, bool, error) {
			result, _, f := c.client.IpamAPI.IpamAsnsList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return system_number.NewSlice(rows), nil
}
