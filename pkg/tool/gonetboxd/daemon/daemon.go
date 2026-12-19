package daemon

import (
	"github.com/funtimecoding/soil/pkg/netbox/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/server"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/service"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/web"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/worker/intent_observer"
	"gorm.io/gorm"
	"sync"
)

type Daemon struct {
	database     *gorm.DB
	client       face.NetBoxClient
	guard        *peer.Guard
	service      *service.Service
	server       *server.Server
	modelContext *model_context.Server
	web          *web.Server
	observer     *intent_observer.Observer
	closeOnce    sync.Once
}
