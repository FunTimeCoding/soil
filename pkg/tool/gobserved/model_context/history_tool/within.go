package history_tool

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/time/window"
)

func within(
	records []record.Record,
	w *window.Window,
) []record.Record {
	var result []record.Record

	for _, r := range records {
		if start, started := w.Start(); started && r.Start.Before(start) {
			continue
		}

		if end, ended := w.End(); ended && !r.Start.Before(end) {
			continue
		}

		result = append(result, r)
	}

	return result
}
