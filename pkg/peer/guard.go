package peer

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker"
	"sync"
	"sync/atomic"
	"time"
)

type Guard struct {
	observe  atomic.Pointer[func(time.Duration)]
	name     string
	address  string
	probe    face.Reachable
	outages  *outage_tracker.Tracker
	logger   *logger.Logger
	reporter face.Reporter
	minimum  time.Duration
	maximum  time.Duration
	wake     chan struct{}
	scope    *cancel_scope.Scope
	clock    func() time.Time
	mutex    sync.Mutex
	served   bool
	trying   bool
	delay    time.Duration
	retry    time.Time
	outcomes map[string]uint64
}
