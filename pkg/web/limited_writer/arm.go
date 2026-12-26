package limited_writer

import "time"

func (w *Writer) arm() bool {
	if w.failure == nil {
		w.failure = w.setDeadline(time.Now().Add(w.limit))
	}

	return w.failure == nil
}
