package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
)

func (c *Client) Tabs(context.Context) ([]*tab.Tab, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	return append([]*tab.Tab{}, c.tabs...), nil
}
