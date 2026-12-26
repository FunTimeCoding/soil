package traffic_writer

import "net/http"

func (w *Writer) begin(status int) {
	upgraded := status == http.StatusSwitchingProtocols

	if w.status != 0 || (status < http.StatusOK && !upgraded) {
		return
	}

	w.status = status
	w.stream = upgraded || w.events()

	if w.stream {
		w.opened()
	}
}
