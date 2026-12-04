package held_writer

import "time"

func (w *Writer) Write(p []byte) (int, error) {
	w.once.Do(func() { close(w.started) })
	time.Sleep(w.hold)

	return w.target.Write(p)
}
