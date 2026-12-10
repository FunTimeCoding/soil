package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
)

func (p *Protocol) HasNodes(
	x context.Context,
	s string,
) (bool, error) {
	nodes, e := run(x, p, chromedp.Nodes(s, chromedp.AtLeast(0)))

	if e != nil {
		return false, e
	}

	return len(nodes) > 0, nil
}
