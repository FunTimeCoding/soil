package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/browser/chromium/scope"
)

func runAttached[T any](
	target context.Context,
	call context.Context,
	a chromedp.Action[T],
) (T, error) {
	if e := scope.Attach(target); e != nil {
		var zero T

		return zero, e
	}

	return chromedp.Run(call, a)
}
