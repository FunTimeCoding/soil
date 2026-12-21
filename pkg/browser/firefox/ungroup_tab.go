package firefox

import (
	"context"
	"fmt"
)

func (c *Client) UngroupTab(x context.Context, identifier int) error {
	_, e := c.send(x, "ungroup_tab", map[string]int{"tab_id": identifier})

	if e != nil {
		return fmt.Errorf("ungroup tab: %w", e)
	}

	return nil
}
