package daemon

import (
	soilFace "github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/server"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/service"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/web"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/worker/raid_log_watcher"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/face"
	"gorm.io/gorm"
	"sync"
)

type Daemon struct {
	database    *gorm.DB
	parser      face.Client
	parserGuard *peer.Guard
	service     *service.Service
	web         *web.Server
	watcher     *raid_log_watcher.Watcher
	logger      *logger.Logger
	reporter    soilFace.Reporter
	closeOnce   sync.Once
	server      *server.Server
}
