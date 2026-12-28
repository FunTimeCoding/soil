package operation_clock

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/time/daily_time"
	"sync"
	"sync/atomic"
	"time"
)

type Clock struct {
	name       string
	tick       func(context.Context) []error
	observe    atomic.Pointer[func(time.Duration)]
	logger     *logger.Logger
	reporter   face.Reporter
	recovery   *recovery.Recovery
	interval   time.Duration
	pace       func() time.Duration
	tickTime   *daily_time.Time
	once       bool
	delayed    bool
	scope      *cancel_scope.Scope
	started    sync.Once
	finished   chan struct{}
	wake       chan struct{}
	wakeSignal <-chan struct{}
}
