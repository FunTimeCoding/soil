package closing_reader

import "io"

type Reader struct {
	text io.Reader
	hook func()
}
