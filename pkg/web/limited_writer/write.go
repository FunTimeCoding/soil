package limited_writer

func (w *Writer) Write(b []byte) (int, error) {
	if !w.arm() {
		return 0, w.failure
	}

	defer w.lift()

	return w.response.Write(b)
}
