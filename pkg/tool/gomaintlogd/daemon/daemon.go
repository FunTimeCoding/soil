package daemon

import (
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/server"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/service"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/web"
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
