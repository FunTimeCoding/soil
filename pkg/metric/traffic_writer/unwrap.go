package traffic_writer

import "net/http"

func (w *Writer) Unwrap() http.ResponseWriter {
	return w.response
}
