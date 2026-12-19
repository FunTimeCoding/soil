package socket_watcher

import (
	chat "github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/socket"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/peer/connection_supervisor"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store"
	"github.com/funtimecoding/soil/pkg/watch/digest/event"
	"time"
)

func New(
	c chat.MattermostClient,
	g *peer.Guard,
	s *store.Store,
	l *logger.Logger,
	r face.Reporter,
) *Watcher {
	result := &Watcher{
		client:   c,
		guard:    g,
		store:    s,
		logger:   l,
		reporter: r,
		index:    map[string]string{},
		buffer:   map[string][]*event.Event{},
		opened:   map[string]time.Time{},
	}
	result.supervisor = connection_supervisor.New(
		constant.SocketPeer,
		socket.New(c, result.Dispatch),
		l,
		r,
	)

	return result
}
