package mock_protocol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (p *Protocol) MustClickQuery(
	x context.Context,
	s string,
) {
	errors.PanicOnError(p.ClickQuery(x, s))
}
