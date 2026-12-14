package daemon

import (
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/service"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/web"
	"sync"
)

type Daemon struct {
	discord      face.DiscordClient
	guard        *peer.Guard
	service      *service.Service
	modelContext *model_context.Server
	web          *web.Server
	closeOnce    sync.Once
}
