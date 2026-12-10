package linkace

import (
	"context"
	"fmt"
)

func (c *Client) DeleteTag(
	x context.Context,
	identifier int,
) error {
	return c.basic.Delete(x, fmt.Sprintf("tags/%d", identifier))
}
