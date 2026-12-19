package daemon

import (
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/service"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/web"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/worker/seed_watcher"
	"gorm.io/gorm"
	"sync"
)

type Daemon struct {
	database     *gorm.DB
	service      *service.Service
	modelContext *model_context.Server
	web          *web.Server
	watcher      *seed_watcher.Watcher
	closeOnce    sync.Once
}
