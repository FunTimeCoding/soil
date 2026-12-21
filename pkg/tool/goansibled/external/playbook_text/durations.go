package playbook_text

import (
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
	"time"
)

func durations(events []*ansible_event.Event) map[string]time.Duration {
	result := map[string]time.Duration{}

	for _, e := range events {
		if e.Task == nil || e.Task.Span == nil || len(e.Hosts) == 0 {
			continue
		}

		if e.Task.Span.End.IsZero() {
			continue
		}

		d := e.Task.Span.End.Sub(e.Task.Span.Start)

		if d > result[e.Task.Identifier] {
			result[e.Task.Identifier] = d
		}
	}

	return result
}
