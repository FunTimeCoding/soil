package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	"slices"
)

func (c *Client) CloseTab(
	_ context.Context,
	identifier string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.tabs = slices.DeleteFunc(
		c.tabs,
		func(t *tab.Tab) bool {
			return t.Identifier == identifier
		},
	)

	return nil
}
