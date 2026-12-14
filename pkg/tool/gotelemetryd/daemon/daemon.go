package daemon

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/server"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/web"
	"gorm.io/gorm"
	"sync"
)

type Daemon struct {
	database     *gorm.DB
	service      *service.Service
	modelContext *model_context.Server
	web          *web.Server
	closeOnce    sync.Once
	server       *server.Server
}
