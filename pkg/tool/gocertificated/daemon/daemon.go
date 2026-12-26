package daemon

import (
	"github.com/funtimecoding/soil/pkg/gitlab/face"
	"github.com/funtimecoding/soil/pkg/peer"
	atlas "github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/service"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/web"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/worker/endpoint_observer"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/worker/expiry_observer"
	"gorm.io/gorm"
)

type Daemon struct {
	database     *gorm.DB
	forge        face.GitLabClient
	guard        *peer.Guard
	observer     *expiry_observer.Observer
	atlas        atlas.Client
	atlasGuard   *peer.Guard
	endpoints    *endpoint_observer.Observer
	service      *service.Service
	modelContext *model_context.Server
	web          *web.Server
	server       *server.Server
}
