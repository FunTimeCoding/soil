package daemon

import (
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/server"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/service"
)

type Daemon struct {
	service *service.Service
	server  *server.Server
}
