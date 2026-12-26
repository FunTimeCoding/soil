package transcript_sweep

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"io"
	"os"
)

func copyFile(
	source string,
	destination string,
) {
	s, e := os.Open(source)
	errors.Panic(e)
	defer errors.PanicClose(s)
	d, f := os.Create(destination)
	errors.Panic(f)
	defer errors.PanicClose(d)
	_, g := io.Copy(d, s)
	errors.Panic(g)
	i, h := os.Stat(source)
	errors.Panic(h)
	errors.Panic(os.Chtimes(destination, i.ModTime(), i.ModTime()))
}
