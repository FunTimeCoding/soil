package protocol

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
	result, okay, e := p.FindNode(x, s, index)
	errors.PanicOnError(e)

	return result, okay
}
