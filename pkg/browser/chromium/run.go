package chromium

import (
	"context"
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/browser/chromium/scope"
)

func (c *Client) Run(
	x context.Context,
	steps ...chromedp.Action[chromedp.Void],
) error {
	if e := c.ready(); e != nil {
		return e
	}

	y, done := scope.Within(x, c.context)
	defer done()

	return c.RunContext(y, steps...)
}
