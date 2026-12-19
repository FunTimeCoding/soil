package daemon

import (
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/server"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/service"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/worker/process_supervisor"
)

type Daemon struct {
	supervisor   *process_supervisor.Supervisor
	service      *service.Service
	server       *server.Server
	modelContext *model_context.Server
}
