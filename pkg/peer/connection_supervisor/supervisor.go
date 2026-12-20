package connection_supervisor

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker/outage_edge"
	"sync"
	"time"
)

type Supervisor struct {
	mutex      sync.Mutex
	serving    bool
	name       string
	connection face.Connection
	outages    *outage_tracker.Tracker
	recovery   *recovery.Recovery
	edge       func(*outage_edge.Edge)
	refusal    func(error)
	minimum    time.Duration
	maximum    time.Duration
	scope      *cancel_scope.Scope
	started    sync.Once
	done       chan struct{}
	outcomes   map[string]uint64
}
