package firefox

import (
	"context"
	"fmt"
)

func (c *Client) Navigate(
	x context.Context,
	identifier int,
	l string,
) error {
	_, e := c.send(
		x,
		"navigate",
		map[string]any{"tab_id": identifier, "url": l},
	)

	if e != nil {
		return fmt.Errorf("navigate: %w", e)
	}

	return nil
}
