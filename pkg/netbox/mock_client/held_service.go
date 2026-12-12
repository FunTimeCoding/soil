package mock_client

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
)

func (c *Client) heldService(identifier int64) (int, error) {
	for i, s := range c.services {
		if s.Identifier == identifier {
			return i, nil
		}
	}

	return 0, not_found.New(constant.ServiceKind, identifier)
}
