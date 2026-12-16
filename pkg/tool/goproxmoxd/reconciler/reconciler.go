package reconciler

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/service"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/instance"
	"github.com/funtimecoding/soil/pkg/worker"
)

type Reconciler struct {
	service   *service.Service
	inventory *instance.Inventory
	logger    *logger.Logger
	reporter  face.Reporter
	clock     *worker.Worker
}
