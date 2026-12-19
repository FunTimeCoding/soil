package daemon

import (
	chat "github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	goclauded "github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/server"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/service"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/worker/socket_watcher"
	"gorm.io/gorm"
	"sync"
)

type Daemon struct {
	database     *gorm.DB
	mattermost   chat.MattermostClient
	guard        *peer.Guard
	connector    goclauded.Client
	rosterGuard  *peer.Guard
	watcher      *socket_watcher.Watcher
	service      *service.Service
	modelContext *model_context.Server
	clocks       []*operation_clock.Clock
	closeOnce    sync.Once
	server       *server.Server
}
