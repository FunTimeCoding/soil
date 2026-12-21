package system

import (
	"bufio"
	"github.com/funtimecoding/soil/pkg/errors"
)

func SaveFile(
	path string,
	text string,
) {
	f := Create(path)
	w := bufio.NewWriter(f)
	_, e := w.WriteString(text)
	errors.Panic(e)
	errors.Panic(w.Flush())
	errors.PanicClose(f)
}
