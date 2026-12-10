package daemon

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/service"
	"github.com/funtimecoding/soil/pkg/worker"
)

type Daemon struct {
	service *service.Service
	guard   *peer.Guard
	clock   *worker.Worker
}
