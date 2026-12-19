package daemon

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/provision/salt/face"
	"github.com/funtimecoding/soil/pkg/provision/server"
	"github.com/funtimecoding/soil/pkg/system/reaper"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/service"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/worker/apply_runner"
	"gorm.io/gorm"
	"sync"
)

type Daemon struct {
	database     *gorm.DB
	reaper       *reaper.Reaper
	salt         face.SaltClient
	guard        *peer.Guard
	runner       *apply_runner.Runner
	service      *service.Service
	modelContext *model_context.Server
	closeOnce    sync.Once
	server       *server.Server
}
