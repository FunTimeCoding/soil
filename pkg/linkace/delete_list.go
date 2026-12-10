package linkace

import (
	"context"
	"fmt"
)

func (c *Client) DeleteList(
	x context.Context,
	identifier int,
) error {
	return c.basic.Delete(x, fmt.Sprintf("lists/%d", identifier))
}
