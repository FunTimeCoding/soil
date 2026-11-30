package daemon

import (
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/service"
	"sync"
)

type Daemon struct {
	discord   face.DiscordClient
	guard     *peer.Guard
	service   *service.Service
	closeOnce sync.Once
}
