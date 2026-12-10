package mock_protocol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (p *Protocol) MustHasNodes(
	x context.Context,
	s string,
) bool {
	result, e := p.HasNodes(x, s)
	errors.PanicOnError(e)

	return result
}
