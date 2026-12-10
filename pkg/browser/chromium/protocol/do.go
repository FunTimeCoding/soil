package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
)

func (p *Protocol) do(
	x context.Context,
	steps ...chromedp.Action[chromedp.Void],
) error {
	_, e := run(x, p, chromedp.Steps(steps...))

	return e
}
