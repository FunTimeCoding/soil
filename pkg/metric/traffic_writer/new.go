package traffic_writer

import "net/http"

func New(
	w http.ResponseWriter,
	q *http.Request,
	opened func(),
) *Writer {
	return &Writer{response: w, request: q, opened: opened}
}
