package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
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

	return Decode(value, result)
}
