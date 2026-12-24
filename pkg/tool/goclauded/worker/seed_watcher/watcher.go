package seed_watcher

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/discovered_file"
	"sync"
)

type Watcher struct {
	sync          func(context.Context, []discovered_file.File) error
	recovery      *recovery.Recovery
	reporter      face.Reporter
	seedDirectory string
	scope         *cancel_scope.Scope
	running       sync.WaitGroup
}
