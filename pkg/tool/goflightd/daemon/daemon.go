package daemon

import (
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/server"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/service"
	"gorm.io/gorm"
	"sync"
)

type Daemon struct {
	database  *gorm.DB
	service   *service.Service
	clocks    []*operation_clock.Clock
	closeOnce sync.Once
	server    *server.Server
}
