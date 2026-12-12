package mock_client

import "github.com/funtimecoding/soil/pkg/netbox/internet_address"

func (c *Client) addressByIdentifier(identifier int64) *internet_address.Address {
	for _, held := range c.addresses {
		for _, a := range held {
			if a.Identifier == identifier {
				return a
			}
		}
	}

	return nil
}
