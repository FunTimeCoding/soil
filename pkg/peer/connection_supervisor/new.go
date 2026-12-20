package connection_supervisor

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer/constant"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker/outage_edge"
)

func New(
	name string,
	c face.Connection,
	l *logger.Logger,
	r face.Reporter,
) *Supervisor {
	o := outage_tracker.New(r)

	return &Supervisor{
		name:       name,
		connection: c,
		outages:    o,
		recovery:   recovery.New(l, r),
		edge:       func(e *outage_edge.Edge) { l.Plain("%s", e) },
		refusal: func(e error) {
			if o.Reportable(e) {
				r.CaptureException(e)
			}
		},
		minimum:  constant.ProbeMinimum,
		maximum:  constant.ProbeMaximum,
		scope:    cancel_scope.New(),
		done:     make(chan struct{}),
		outcomes: map[string]uint64{},
	}
}
