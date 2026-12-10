package mock_protocol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (p *Protocol) MustClickSearch(
	x context.Context,
	s string,
) {
	errors.PanicOnError(p.ClickSearch(x, s))
}
