package event_writer

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/event_line"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/task_result"
)

func (w *Writer) record(line []byte) {
	line = bytes.TrimSpace(line)

	if len(line) == 0 {
		return
	}

	w.sequence++
	var rows []*task_result.Result

	if e, f := ansible_event.Parse(line); f == nil {
		rows = w.projection.Add(e)
	}

	if e := w.store.Append(
		w.context,
		event_line.New(w.run, w.sequence, string(line)),
		rows,
	); e != nil {
		w.reporter.CaptureException(e)
	}
}
