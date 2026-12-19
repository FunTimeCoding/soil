package lifecycle

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle/registered_worker"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"time"
)

type Lifecycle struct {
	component []face.Component
	drainer   []*registered_worker.Worker
	logger    *logger.Logger
	grace     time.Duration
}
