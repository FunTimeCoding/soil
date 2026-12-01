package body_reader

import (
	"errors"
	"io"
)

func (r *Reader) Read(p []byte) (int, error) {
	n, e := r.reader.Read(p)

	if e != nil && !errors.Is(e, io.EOF) {
		r.failure = e
	}

	return n, e
}
