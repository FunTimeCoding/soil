package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/firefox/tab"
)

func (c *Client) Tabs(x context.Context) ([]*tab.Tab, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return c.tabs, nil
}
