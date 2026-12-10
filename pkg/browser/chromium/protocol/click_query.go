package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
)

func (p *Protocol) ClickQuery(
	x context.Context,
	s string,
) error {
	return p.do(x, chromedp.Click(chromedp.CSS(s), chromedp.NodeVisible))
}
