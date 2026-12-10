package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustTabs(x context.Context) []*tab.Tab {
	result, e := c.Tabs(x)
	errors.PanicOnError(e)

	return result
}
