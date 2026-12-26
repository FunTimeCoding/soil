package traffic_writer

func (w *Writer) WriteHeader(status int) {
	w.begin(status)
	w.response.WriteHeader(status)
}
