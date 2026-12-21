package firefox

import (
	"context"
	"fmt"
)

func (c *Client) CloseTab(x context.Context, identifier int) error {
	_, e := c.send(x, "close_tab", map[string]int{"tab_id": identifier})

	if e != nil {
		return fmt.Errorf("close tab: %w", e)
	}

	return nil
}
