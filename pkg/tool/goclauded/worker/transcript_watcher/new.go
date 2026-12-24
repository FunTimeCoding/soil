package transcript_watcher

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/log/logger"
)

func New(
	rescan func(context.Context) []error,
	sync func(
		context.Context,
		string,
		string,
	),
	directories func() []string,
	harbor string,
	l *logger.Logger,
	r face.Reporter,
) *Watcher {
	return &Watcher{
		scope:       cancel_scope.New(),
		rescan:      rescan,
		sync:        sync,
		directories: directories,
		recovery:    recovery.New(l, r),
		reporter:    r,
		harbor:      harbor,
		changed:     make(map[string]string),
		done:        make(chan struct{}),
	}
}
