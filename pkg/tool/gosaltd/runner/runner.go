package runner

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/provision/runner"
	saltFace "github.com/funtimecoding/soil/pkg/provision/salt/face"
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/worker"
)

type Runner struct {
	provision *runner.Runner
	store     *store.Store
	salt      saltFace.SaltClient
	guard     *peer.Guard
	keyClock  *worker.Worker
	logger    *logger.Logger
	reporter  face.Reporter
}
