package file_download

import (
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"io"
)

func (d *Download) Write(
	base string,
	name string,
) error {
	r := requester.NewAbsolute()
	defer r.Close()
	q := request.Absolute(d.locator)

	for k, values := range d.header {
		for _, v := range values {
			q.WithHeader(k, v)
		}
	}

	_, e := Save(
		base,
		name,
		func(w io.Writer) (int64, error) {
			return r.Stream(q, w)
		},
	)

	return e
}
