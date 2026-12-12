package chromium

import (
	"context"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/browser/chromium/scope"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"time"
)

func (c *Client) Activate(
	x context.Context,
	targetIdentifier string,
) {
	console.Line("  Activate")
	start := time.Now()
	console.Format("    Start %v\n", start.Format(timeConstant.Micro))
	b, e := c.browser()
	errors.PanicOnError(e)
	t1 := time.Now()
	y, done := scope.Within(x, c.context)
	defer done()
	_, e = cdp.Call(
		y,
		b,
		target.ActivateTarget,
		target.ActivateTargetParams{TargetID: target.ID(targetIdentifier)},
	)
	errors.PanicOnError(e)
	console.Format("    ActivateTarget took %v\n", time.Since(t1))
	t2 := time.Now()
	t, e := c.TargetContext(targetIdentifier)
	errors.PanicOnError(e)
	errors.PanicOnError(scope.Attach(t))
	z, finish := scope.Within(x, t)
	defer finish()
	_, e = chromedp.Call(z, page.Reload, page.ReloadParams{})
	console.Format("    Reload took %v (error: %v)\n", time.Since(t2), e)
	errors.PanicOnError(e)
	console.Format("    Complete after: %v\n", time.Since(start))
}
