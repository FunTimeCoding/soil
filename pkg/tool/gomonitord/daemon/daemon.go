package daemon

import (
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/server"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/service"
	"gorm.io/gorm"
	"net/http"
)

type Daemon struct {
	database *gorm.DB
	service  *service.Service
	server   *server.Server
	claims   http.HandlerFunc
}
