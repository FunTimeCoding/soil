package daemon

import (
	"github.com/funtimecoding/soil/pkg/tool/goagentd/server"
	"github.com/funtimecoding/soil/pkg/tool/goagentd/service"
	"github.com/funtimecoding/soil/pkg/tool/goagentd/worker/agent_runner"
)

type Daemon struct {
	runner  *agent_runner.Runner
	service *service.Service
	server  *server.Server
}
