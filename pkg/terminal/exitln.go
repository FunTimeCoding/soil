package terminal

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (t *Terminal) Exitln(a ...any) {
	if t.endInterrupted(a) {
		return
	}

	_, e := fmt.Fprintln(t.failure, a...)
	errors.PanicOnError(e)
	t.Exit(1)
}
