package traffic_writer

import "net/http"

func (w *Writer) Flush() {
	w.begin(http.StatusOK)

	if f, okay := w.response.(http.Flusher); okay {
		f.Flush()
	}
}
