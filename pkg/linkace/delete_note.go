package linkace

import (
	"context"
	"fmt"
)

func (c *Client) DeleteNote(
	x context.Context,
	identifier int,
) error {
	return c.basic.Delete(x, fmt.Sprintf("notes/%d", identifier))
}
