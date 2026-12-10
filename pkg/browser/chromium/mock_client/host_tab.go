package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	"strings"
)

func (c *Client) HostTab(
	_ context.Context,
	s string,
) (*tab.Tab, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	for _, t := range c.tabs {
		if strings.Contains(t.Locator, s) {
			return t, nil
		}
	}

	return nil, nil
}
