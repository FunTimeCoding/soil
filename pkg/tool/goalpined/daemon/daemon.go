package daemon

import (
	"github.com/funtimecoding/soil/pkg/tool/goalpined/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goalpined/server"
	"github.com/funtimecoding/soil/pkg/tool/goalpined/service"
)

type Daemon struct {
	service      *service.Service
	modelContext *model_context.Server
	packageRoot  string
	server       *server.Server
}
