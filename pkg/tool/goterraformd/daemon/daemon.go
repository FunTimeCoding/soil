package daemon

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/provision/face"
	"github.com/funtimecoding/soil/pkg/provision/metric/success_collector"
	"github.com/funtimecoding/soil/pkg/provision/server"
	"github.com/funtimecoding/soil/pkg/system/reaper"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/service"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/worker/apply_runner"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/worker/lock_observer"
	"gorm.io/gorm"
	"sync"
)

type Daemon struct {
	database     *gorm.DB
	reaper       *reaper.Reaper
	downstream   []face.Client
	guards       []*peer.Guard
	runner       *apply_runner.Runner
	success      *success_collector.Collector
	lock         *lock_observer.Observer
	service      *service.Service
	modelContext *model_context.Server
	closeOnce    sync.Once
	server       *server.Server
}
