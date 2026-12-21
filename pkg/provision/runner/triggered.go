package runner

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/types/trigger"
)

func (r *Runner) triggered(x context.Context, request trigger.Request) {
	if request.Update {
		r.recovery.RunContext(x, func() { r.gitSync(x) })
	}

	source := constant.RunnerTriggerManual

	if request.Downstream {
		source = constant.RunnerTriggerDownstream
		held := false
		r.recovery.RunContext(x, func() { held = r.holding(x, source) })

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

	r.initialize(x)
	var value any
	r.recovery.RunContext(
		x,
		func() {
			value = r.apply(x, request.Parameters, source)
		},
	)

	if value == nil {
		r.respond(request, nil, fmt.Errorf("apply failed"))

		return
	}

	r.respond(request, value, nil)
}
