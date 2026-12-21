package errors

import "io"

func PanicClose(c io.Closer) {
	Panic(c.Close())
}
