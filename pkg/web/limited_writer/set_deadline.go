package limited_writer

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"net/http"
	"time"
)

func (w *Writer) setDeadline(t time.Time) error {
	e := w.controller.SetWriteDeadline(t)

	if errors.Is(e, http.ErrNotSupported) {
		return nil
	}

	return e
}
