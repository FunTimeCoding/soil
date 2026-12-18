package hold

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer/constant"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker/edge"
)

func New(
	name string,
	c face.Connection,
	l *logger.Logger,
	r face.Reporter,
) *Hold {
	x, cancel := context.WithCancel(context.Background())
	o := outage_tracker.New(r)

	return &Hold{
		name:       name,
		connection: c,
		outages:    o,
		recovery:   recovery.New(l, r),
		edge:       func(e *edge.Edge) { l.Plain("%s", e) },
		refusal: func(e error) {
			if o.Reportable(e) {
				r.CaptureException(e)
			}
		},
		minimum: constant.ProbeMinimum,
		maximum: constant.ProbeMaximum,
		context: x,
		cancel:  cancel,
		done:    make(chan struct{}),
	}
}
