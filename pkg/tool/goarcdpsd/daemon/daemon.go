package daemon

import (
	"github.com/funtimecoding/soil/pkg/folder_watcher"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/face"
)

type Daemon struct {
	raid    face.Client
	guard   *peer.Guard
	clock   *operation_clock.Clock
	watcher *folder_watcher.Watcher
}
