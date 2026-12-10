package mock_protocol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (p *Protocol) MustWaitVisible(
	x context.Context,
	s string,
) {
	errors.PanicOnError(p.WaitVisible(x, s))
}
