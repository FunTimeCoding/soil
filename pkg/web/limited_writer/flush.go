package limited_writer

func (w *Writer) Flush() {
	if !w.arm() {
		return
	}

	defer w.lift()
	w.flusher.Flush()
}
