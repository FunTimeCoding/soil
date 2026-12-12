package mock_client

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func (c *Client) assignAddresses(
	v *netbox.Service,
	identifiers []int64,
) {
	var result []netbox.BriefIPAddress

	for _, i := range identifiers {
		if a := c.addressByIdentifier(i); a != nil {
			result = append(
				result,
				*netbox.NewBriefIPAddress(
					a.Name,
					a.Name,
					netbox.BriefIPAddressFamily{},
					i,
					nil,
					"",
				),
			)
		}
	}

	v.Ipaddresses = result
}
