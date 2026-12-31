package closing_reader

import "io"

func New(
	text io.Reader,
	hook func(),
) *Reader {
	return &Reader{text: text, hook: hook}
}
