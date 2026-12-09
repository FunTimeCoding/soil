package daemon

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/worker"
)

type Daemon struct {
	guard *peer.Guard
	clock *worker.Worker
}
