package chromium

import (
	"context"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/target"
	"github.com/funtimecoding/soil/pkg/browser/chromium/scope"
)

func (c *Client) CreateTab(
	x context.Context,
	l string,
) (string, error) {
	b, e := c.browser()

	if e != nil {
		return "", e
	}

	y, done := scope.Within(x, c.context)
	defer done()
	result, e := cdp.Call(
		y,
		b,
		target.CreateTarget,
		target.CreateTargetParams{URL: l},
	)

	if e != nil {
		return "", e
	}

	return string(result.TargetID), nil
}
