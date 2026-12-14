package daemon

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/server"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/service"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/web"
)

type Daemon struct {
	guard        *peer.Guard
	service      *service.Service
	modelContext *model_context.Server
	web          *web.Server
	server       *server.Server
}
