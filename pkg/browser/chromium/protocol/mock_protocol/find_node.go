package mock_protocol

import (
	"context"
	"github.com/chromedp/chromedp"
)

func (p *Protocol) FindNode(
	_ context.Context,
	_ string,
	_ int,
) (*chromedp.Node, bool, error) {
	return nil, false, nil
}
