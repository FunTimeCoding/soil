package file_download

import "github.com/funtimecoding/soil/pkg/errors"

func (d *Download) MustTo(
	base string,
	name string,
) {
	errors.PanicOnError(d.To(base, name))
}
