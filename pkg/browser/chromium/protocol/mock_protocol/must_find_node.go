package mock_protocol

import (
	"context"
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (p *Protocol) MustFindNode(
	x context.Context,
	s string,
	index int,
) (*chromedp.Node, bool) {
	result, found, e := p.FindNode(x, s, index)
	errors.Panic(e)

	return result, found
}
