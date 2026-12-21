package task_projection

import (
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/task_result"
)

func taskRow(
	play string,
	notified bool,
	kind string,
	task *ansible_event.Unit,
	host string,
	o *ansible_event.Outcome,
) *task_result.Result {
	result := task_result.New(
		play,
		task.Name,
		task.Identifier,
		notified,
		host,
		status(kind, o),
		o.Changed,
	)

	if task.Span != nil {
		result.Start = task.Span.Start
		result.End = task.Span.End
	}

	return result
}
