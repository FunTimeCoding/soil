package body_reader

import "io"

type Reader struct {
	reader  io.Reader
	failure error
}
