package mock_protocol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (p *Protocol) MustOuter(
	x context.Context,
	s string,
) string {
	result, e := p.Outer(x, s)
	errors.PanicOnError(e)

	return result
}
