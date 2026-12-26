package limited_writer

import (
	"net/http"
	"time"
)

func New(
	w http.ResponseWriter,
	f http.Flusher,
	limit time.Duration,
) *Writer {
	result := &Writer{
		response:   w,
		flusher:    f,
		controller: http.NewResponseController(w),
		limit:      limit,
	}
	result.lift()

	return result
}
