package mock_protocol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (p *Protocol) MustSave(
	x context.Context,
	locator string,
	filename string,
) {
	errors.PanicOnError(p.Save(x, locator, filename))
}
