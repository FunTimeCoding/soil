package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
)

func run[T any](
	x context.Context,
	p *Protocol,
	a chromedp.Action[T],
) (T, error) {
	return runWithin(x, p, p.timeout, a)
}
