package mock_protocol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (p *Protocol) MustBody(x context.Context) string {
	result, e := p.Body(x)
	errors.PanicOnError(e)

	return result
}
