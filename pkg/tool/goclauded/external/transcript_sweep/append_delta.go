package transcript_sweep

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"io"
	"os"
)

func appendDelta(
	source string,
	destination string,
	offset int64,
) {
	s, e := os.Open(source)
	errors.Panic(e)
	defer errors.PanicClose(s)
	_, e = s.Seek(offset, io.SeekStart)
	errors.Panic(e)
	d, f := os.OpenFile(destination, os.O_APPEND|os.O_WRONLY, 0644)
	errors.Panic(f)
	defer errors.PanicClose(d)
	_, g := io.Copy(d, s)
	errors.Panic(g)
	i, h := os.Stat(source)
	errors.Panic(h)
	errors.Panic(os.Chtimes(destination, i.ModTime(), i.ModTime()))
}
