package daemon

import (
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/server"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/service"
)

type Daemon struct {
	service      *service.Service
	modelContext *model_context.Server
	server       *server.Server
}
