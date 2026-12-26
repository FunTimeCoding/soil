package limited_writer

func (w *Writer) WriteHeader(status int) {
	w.response.WriteHeader(status)
}
