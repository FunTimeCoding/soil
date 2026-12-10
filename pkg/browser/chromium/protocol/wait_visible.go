package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
)

func (p *Protocol) WaitVisible(
	x context.Context,
	s string,
) error {
	return p.do(x, chromedp.WaitVisible(s))
}
