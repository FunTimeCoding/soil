package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
)

func (p *Protocol) Screenshot(x context.Context) ([]byte, error) {
	return run(x, p, chromedp.CaptureScreenshot())
}
