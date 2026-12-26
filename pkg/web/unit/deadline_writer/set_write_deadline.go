package deadline_writer

import "time"

func (w *Writer) SetWriteDeadline(time.Time) error {
	return w.Failure
}
