package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
)

func (p *Protocol) Evaluate(
	x context.Context,
	expression string,
	result any,
) error {
	value, e := run(x, p, chromedp.Evaluate[[]byte](expression))

	if e != nil {
		return e
	}

	return chromium.Decode(value, result)
}
