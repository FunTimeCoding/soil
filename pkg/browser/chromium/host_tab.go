package chromium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	"strings"
)

func (c *Client) HostTab(
	x context.Context,
	s string,
) (*tab.Tab, error) {
	tabs, e := c.Tabs(x)

	if e != nil {
		return nil, e
	}

	for _, t := range tabs {
		if strings.Contains(t.Locator, s) {
			return t, nil
		}
	}

	return nil, nil
}
