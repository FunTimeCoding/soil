package errors

import "io"

func PanicClose(c io.Closer) {
	if e := c.Close(); e != nil {
		panic(e)
	}
}

func Panic(e error) {
	if e != nil {
		panic(e)
	}
}
