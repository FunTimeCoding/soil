package operation_clock

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/time/daily_time"
	"sync"
	"time"
)

type Clock struct {
	tick       func(context.Context) []error
	logger     *logger.Logger
	reporter   face.Reporter
	recovery   *recovery.Recovery
	interval   time.Duration
	pace       func() time.Duration
	at         *daily_time.Time
	once       bool
	delayed    bool
	scope      *cancel_scope.Scope
	started    sync.Once
	finished   chan struct{}
	wake       chan struct{}
	wakeSignal <-chan struct{}
}
