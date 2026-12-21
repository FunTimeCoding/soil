package chromium

import (
	"context"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"
)

func (c *Client) Start(x context.Context) {
	y := c.scope.Open(x)
	c.connecting.Lock()
	defer c.connecting.Unlock()
	c.allocator, c.allocatorCancel = remote.NewAllocator(y, c.locator)
	c.context, c.cancel = chromedp.NewContext(c.allocator)
}
