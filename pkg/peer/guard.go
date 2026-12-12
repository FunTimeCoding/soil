package peer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker"
	"sync"
	"time"
)

type Guard struct {
	name     string
	address  string
	probe    face.Reachable
	outages  *outage_tracker.Tracker
	logger   *logger.Logger
	reporter face.Reporter
	minimum  time.Duration
	maximum  time.Duration
	wake     chan struct{}
	context  context.Context
	cancel   context.CancelFunc
	clock    func() time.Time
	mutex    sync.Mutex
	served   bool
	trying   bool
	delay    time.Duration
	retry    time.Time
	outcomes map[string]uint64
}
