package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
)

func (p *Protocol) Location(x context.Context) (string, error) {
	return run(x, p, chromedp.Location())
}
