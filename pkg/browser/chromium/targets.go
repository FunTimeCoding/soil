package chromium

import (
	"context"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/browser/chromium/scope"
)

func (c *Client) Targets(x context.Context) ([]*target.Info, error) {
	if e := c.ready(); e != nil {
		return nil, e
	}

	y, done := scope.Within(x, c.context)
	defer done()

	return chromedp.Targets(y)
}
