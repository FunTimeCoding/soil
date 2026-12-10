package mock_protocol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (p *Protocol) MustEnterText(
	x context.Context,
	s string,
	text string,
) {
	errors.PanicOnError(p.EnterText(x, s, text))
}
