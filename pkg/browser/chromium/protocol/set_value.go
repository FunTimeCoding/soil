package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
)

func (p *Protocol) SetValue(
	x context.Context,
	s string,
	value string,
) error {
	return p.do(x, chromedp.SetValue(chromedp.CSS(s), value))
}
