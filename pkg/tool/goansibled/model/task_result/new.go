package task_result

import "github.com/funtimecoding/soil/pkg/tool/goansibled/types/run_event"

func New(
	play string,
	notified bool,
	kind string,
	task *run_event.Unit,
	host string,
	o *run_event.Outcome,
) *Result {
	result := &Result{
		Play:           play,
		Task:           task.Name,
		TaskIdentifier: task.Identifier,
		Notified:       notified,
		Host:           host,
		Status:         status(kind, o),
		Changed:        o.Changed,
	}

	if task.Span != nil {
		result.Start = task.Span.Start
		result.End = task.Span.End
	}

	return result
}
