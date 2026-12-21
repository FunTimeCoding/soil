package raid_log_watcher

import (
	"context"
	"github.com/fsnotify/fsnotify"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"sync"
)

type Watcher struct {
	handle func(
		context.Context,
		fsnotify.Event,
	) []error
	paths    []string
	prepare  []func(context.Context) []error
	logger   *logger.Logger
	reporter face.Reporter
	recovery *recovery.Recovery
	scope    *cancel_scope.Scope
	running  sync.WaitGroup
}
