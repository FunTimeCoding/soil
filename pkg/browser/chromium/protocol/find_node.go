package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
)

func (p *Protocol) FindNode(
	x context.Context,
	s string,
	index int,
) (*chromedp.Node, bool, error) {
	nodes, e := run(x, p, chromedp.Nodes(chromedp.CSSAll(s)))

	if e != nil {
		return nil, false, e
	}

	if index < 0 || index >= len(nodes) {
		return nil, false, nil
	}

	return nodes[index], true, nil
}
