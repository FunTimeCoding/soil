package file_download

import "github.com/funtimecoding/soil/pkg/errors"

func (d *Download) MustWrite(
	base string,
	name string,
) {
	errors.PanicOnError(d.Write(base, name))
}
