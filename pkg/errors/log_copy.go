package errors

import (
	"io"
	"net"
	"os"
)

func LogCopy(
	_ int64,
	e error,
) {
	if !Is(e, net.ErrClosed) && !Is(e, os.ErrClosed) && !Is(e, io.EOF) {
		Log(e)
	}
}
