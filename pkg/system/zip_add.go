package system

import (
	"archive/zip"
	"github.com/funtimecoding/soil/pkg/errors"
	"os"
)

func ZipAdd(
	w *zip.Writer,
	f *os.File,
	path string,
) {
	write, e := w.Create(path)
	errors.Panic(e)
	Copy(f, write)
}
