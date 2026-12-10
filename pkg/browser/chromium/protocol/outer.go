package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
)

func (p *Protocol) Outer(
	x context.Context,
	s string,
) (string, error) {
	return run(x, p, chromedp.OuterHTML(s))
}
