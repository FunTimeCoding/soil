package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
)

func (p *Protocol) ClickSearch(
	x context.Context,
	s string,
) error {
	return p.do(x, chromedp.Click(chromedp.Search(s), chromedp.NodeVisible))
}
