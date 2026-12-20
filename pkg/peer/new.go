package peer

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer/constant"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker"
	"time"
)

func New(
	name string,
	address string,
	p face.Reachable,
	l *logger.Logger,
	r face.Reporter,
) *Guard {
	return &Guard{
		name:     name,
		address:  address,
		probe:    p,
		outages:  outage_tracker.New(r),
		logger:   l,
		reporter: r,
		minimum:  constant.ProbeMinimum,
		maximum:  constant.ProbeMaximum,
		wake:     make(chan struct{}, 1),
		scope:    cancel_scope.New(),
		clock:    time.Now,
		outcomes: map[string]uint64{},
	}
}
