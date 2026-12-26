package limited_writer

import "time"

func (w *Writer) lift() {
	w.failure = w.setDeadline(time.Time{})
}
