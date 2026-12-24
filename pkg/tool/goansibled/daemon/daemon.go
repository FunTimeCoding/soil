package daemon

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/provision/metric/success_collector"
	"github.com/funtimecoding/soil/pkg/provision/server"
	"github.com/funtimecoding/soil/pkg/system/reaper"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/service"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/worker/apply_runner"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"gorm.io/gorm"
	"sync"
)

type Daemon struct {
	database       *gorm.DB
	reaper         *reaper.Reaper
	runner         *apply_runner.Runner
	success        *success_collector.Collector
	inventory      face.Client
	inventoryGuard *peer.Guard
	service        *service.Service
	modelContext   *model_context.Server
	closeOnce      sync.Once
	server         *server.Server
}
