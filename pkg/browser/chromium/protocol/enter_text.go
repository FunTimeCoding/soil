package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
)

func (p *Protocol) EnterText(
	x context.Context,
	s string,
	text string,
) error {
	return p.do(
		x,
		chromedp.Click(s),
		chromedp.SendKeys(s, text),
		chromedp.KeyEvent("\r"),
	)
}
