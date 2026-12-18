package runner

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/types/trigger"
)

func (r *Runner) triggered(request trigger.Request) {
	if request.Update {
		r.recovery.Run(func() { r.gitSync() })
	}

	source := constant.RunnerTriggerManual

	if request.Downstream {
		source = constant.RunnerTriggerDownstream
		held := false
		r.recovery.Run(func() { held = r.holding(source) })

		if held {
			r.respond(
				request,
				nil,
				unavailable.Format(
					constant.RunnerPausedFormat,
					r.Paused().Reason,
				),
			)

			return
		}
	}

	if r.initFunction != nil {
		r.recovery.Run(r.initFunction)
	}

	var value any
	r.recovery.Run(
		func() {
			value = r.apply(request.Parameters, source)
		},
	)

	if value == nil {
		r.respond(request, nil, fmt.Errorf("apply failed"))

		return
	}

	r.respond(request, value, nil)
}
