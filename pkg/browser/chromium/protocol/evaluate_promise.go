package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
)

func (p *Protocol) EvaluatePromise(
	x context.Context,
	expression string,
	result any,
) error {
	value, e := run(
		x,
		p,
		chromedp.Evaluate[[]byte](expression, chromedp.EvalAwaitPromise),
	)

	if e != nil {
		return e
	}

	return chromium.Decode(value, result)
}
