package task_result

import (
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/types/run_event"
)

func status(
	kind string,
	o *run_event.Outcome,
) string {
	switch kind {
	case constant.EventRunnerFailed:
		if o.Ignored {
			return constant.TaskStatusIgnored
		}

		return constant.TaskStatusFailed
	case constant.EventRunnerSkipped:
		return constant.TaskStatusSkipped
	case constant.EventRunnerUnreachable:
		return constant.TaskStatusUnreachable
	}

	if o.Changed {
		return constant.TaskStatusChanged
	}

	return constant.TaskStatusOkay
}
