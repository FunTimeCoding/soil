package errors

import "io"

func LogClose(c io.Closer) {
	Log(c.Close())
}
