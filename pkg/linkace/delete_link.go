package linkace

import (
	"context"
	"fmt"
)

func (c *Client) DeleteLink(
	x context.Context,
	identifier int,
) error {
	return c.basic.Delete(x, fmt.Sprintf("links/%d", identifier))
}
