package seed_watcher

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/discovered_file"
)

func New(
	sync func(context.Context, []discovered_file.File) error,
	seedDirectory string,
	l *logger.Logger,
	r face.Reporter,
) *Watcher {
	return &Watcher{
		sync:          sync,
		recovery:      recovery.New(l, r),
		reporter:      r,
		seedDirectory: seedDirectory,
		scope:         cancel_scope.New(),
	}
}
