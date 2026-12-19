package apply_runner

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/provision/runner"
	saltFace "github.com/funtimecoding/soil/pkg/provision/salt/face"
	"github.com/funtimecoding/soil/pkg/provision/store"
)

type Runner struct {
	provision *runner.Runner
	store     *store.Store
	salt      saltFace.SaltClient
	guard     *peer.Guard
	keyClock  *operation_clock.Clock
	logger    *logger.Logger
	reporter  face.Reporter
}
