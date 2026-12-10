package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustHostTab(
	x context.Context,
	s string,
) *tab.Tab {
	result, e := c.HostTab(x, s)
	errors.PanicOnError(e)

	return result
}
