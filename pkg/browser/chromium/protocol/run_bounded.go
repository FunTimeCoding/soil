package protocol

import (
	"context"
	"fmt"
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/browser/chromium/scope"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors/remediable"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"time"
)

func runBounded[T any](
	x context.Context,
	p *Protocol,
	bound time.Duration,
	a chromedp.Action[T],
) (T, error) {
	t, f := p.target()

	if f != nil {
		var zero T

		return zero, f
	}

	y, done := scope.Link(x, t)
	defer done()

	if bound <= 0 {
		return runAttached(t, y, a)
	}

	var result T
	finished := make(chan error, 1)
	go func() {
		v, e := runAttached(t, y, a)
		result = v
		finished <- e
	}()

	select {
	case e := <-finished:
		return result, e
	case <-time.After(bound):
		var zero T

		return zero, remediable.Wrap(
			timeout.Format(
				"%s: %s",
				constant.ChromiumBrowserTab,
				fmt.Sprintf(constant.ChromiumTimeoutFormat, bound),
			),
			constant.ChromiumWakeRemedy,
			constant.ChromiumAsleep,
		)
	}
}
