package traffic_writer

import (
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"net/http"
)

func (w *Writer) Status() int {
	if w.status != 0 {
		return w.status
	}

	if w.request.Context().Err() != nil {
		return errorsConstant.ClientClosedStatus
	}

	return http.StatusOK
}
