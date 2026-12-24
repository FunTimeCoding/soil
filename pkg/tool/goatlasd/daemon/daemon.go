package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/lease_collector"
	atlas "github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric/dependency_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric/power_state_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/service"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/worker/source_observer"
	netbox "github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"gorm.io/gorm"
	"sync"
)

type Daemon struct {
	database     *gorm.DB
	netbox       netbox.Client
	netboxGuard  *peer.Guard
	peers        []face.Closer
	guards       []*peer.Guard
	collectors   []atlas.Collector
	lease        *lease_collector.Collector
	service      *service.Service
	web          *web.Server
	observer     *source_observer.Observer
	powerStates  *power_state_collector.Collector
	dependencies *dependency_collector.Collector
	restClock    face.Worker
	logger       *logger.Logger
	reporter     face.Reporter
	closeOnce    sync.Once
	server       *server.Server
	modelContext *model_context.Server
}
