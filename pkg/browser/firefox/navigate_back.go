package firefox

import (
	"context"
	"fmt"
)

func (c *Client) NavigateBack(x context.Context, identifier int) error {
	_, e := c.send(x, "navigate_back", map[string]int{"tab_id": identifier})

	if e != nil {
		return fmt.Errorf("navigate back: %w", e)
	}

	return nil
}
