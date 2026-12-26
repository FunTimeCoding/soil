package traffic_writer

import "net/http"

func (w *Writer) Write(b []byte) (int, error) {
	w.begin(http.StatusOK)

	return w.response.Write(b)
}
