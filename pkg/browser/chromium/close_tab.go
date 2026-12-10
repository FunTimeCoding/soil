package chromium

import (
	"context"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/target"
	"github.com/funtimecoding/soil/pkg/browser/chromium/scope"
)

func (c *Client) CloseTab(
	x context.Context,
	identifier string,
) error {
	b, e := c.browser()

	if e != nil {
		return e
	}

	y, done := scope.Within(x, c.context)
	defer done()
	_, e = cdp.Call(
		y,
		b,
		target.CloseTarget,
		target.CloseTargetParams{TargetID: target.ID(identifier)},
	)

	return e
}
