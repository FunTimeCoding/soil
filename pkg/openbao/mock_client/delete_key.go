package mock_client

import (
	"context"
	"fmt"
)

func (c *Client) DeleteKey(
	_ context.Context,
	mount string,
	identifier string,
) error {
	if e := c.refused(); e != nil {
		return e
	}

	n := c.mounted(mount)

	for _, i := range n.Issuer {
		if i.Key == identifier {
			return fmt.Errorf("key in use by issuer: %s", i.Identifier)
		}
	}

	delete(n.Key, identifier)

	return nil
}
