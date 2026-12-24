package transcript_watcher

import (
	"context"
	"github.com/fsnotify/fsnotify"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"sync"
)

type Watcher struct {
	scope  *cancel_scope.Scope
	rescan func(context.Context) []error
	sync   func(
		context.Context,
		string,
		string,
	)
	directories func() []string
	recovery    *recovery.Recovery
	reporter    face.Reporter
	harbor      string
	changed     map[string]string
	notifier    *fsnotify.Watcher
	started     sync.Once
	done        chan struct{}
}
