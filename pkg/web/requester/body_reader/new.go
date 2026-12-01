package body_reader

import "io"

func New(r io.Reader) *Reader {
	return &Reader{reader: r}
}
