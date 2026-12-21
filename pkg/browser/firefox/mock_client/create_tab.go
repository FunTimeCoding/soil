package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/firefox/tab"
)

func (c *Client) CreateTab(x context.Context, l string) (*tab.Tab, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if e := c.failures.Caller(); e != nil {
		return tab.Stub(), e
	}

	t := tab.New()
	t.Identifier = c.nextIdentifier
	t.Locator = l
	t.Status = "complete"
	c.nextIdentifier++
	c.tabs = append(c.tabs, t)

	return t, nil
}
