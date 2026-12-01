package event_writer

import "bytes"

func (w *Writer) Write(p []byte) (int, error) {
	w.pending = append(w.pending, p...)

	for {
		end := bytes.IndexByte(w.pending, '\n')

		if end < 0 {
			break
		}

		w.record(w.pending[:end])
		w.pending = w.pending[end+1:]
	}

	return len(p), nil
}
