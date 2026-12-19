package socket_watcher

import (
	chat "github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/peer/connection_supervisor"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store"
	"github.com/funtimecoding/soil/pkg/watch/digest/event"
	"sync"
	"time"
)

type Watcher struct {
	client     chat.MattermostClient
	guard      *peer.Guard
	store      *store.Store
	logger     *logger.Logger
	reporter   face.Reporter
	supervisor *connection_supervisor.Supervisor
	self       string
	index      map[string]string
	buffer     map[string][]*event.Event
	opened     map[string]time.Time
	running    bool
	once       sync.Once
	mutex      sync.Mutex
}
