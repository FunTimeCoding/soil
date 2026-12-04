package held_writer

func (w *Writer) Started() <-chan struct{} {
	return w.started
}
