package daemon

import (
	"github.com/funtimecoding/soil/pkg/tool/gooutpostd/server"
	"github.com/funtimecoding/soil/pkg/tool/gooutpostd/service"
)

type Daemon struct {
	service *service.Service
	server  *server.Server
}
