package event_writer

func (w *Writer) Flush() {
	if len(w.pending) == 0 {
		return
	}

	w.record(w.pending)
	w.pending = nil
}
