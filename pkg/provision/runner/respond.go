package runner

import "github.com/funtimecoding/soil/pkg/provision/types/trigger"

func (r *Runner) respond(
	request trigger.Request,
	value any,
	e error,
) {
	if request.Response == nil {
		return
	}

	result := trigger.NewResult()
	result.Value = value
	result.Error = e
	request.Response <- result
}
