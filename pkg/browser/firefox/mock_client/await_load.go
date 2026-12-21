package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/firefox/tab"
)

func (c *Client) AwaitLoad(
	x context.Context,
	identifier int,
	_ string,
	_ int,
) (*tab.Tab, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if e := c.failures.Caller(); e != nil {
		return tab.Stub(), e
	}

	_, t, f := c.findTab(identifier)

	if f != nil {
		return tab.Stub(), f
	}

	return t, nil
}
