package daemon

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/server"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/service"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/web"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/worker/alert_observer"
	"gorm.io/gorm"
	"sync"
)

type Daemon struct {
	database     *gorm.DB
	alertmanager face.AlertmanagerClient
	guard        *peer.Guard
	service      *service.Service
	modelContext *model_context.Server
	web          *web.Server
	observer     *alert_observer.Observer
	closeOnce    sync.Once
	server       *server.Server
}
