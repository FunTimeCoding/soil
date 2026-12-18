package file_download

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (d *Download) MustWrite(
	x context.Context,
	base string,
	name string,
) {
	errors.PanicOnError(d.Write(x, base, name))
}
