package daemon

import (
	"github.com/funtimecoding/soil/pkg/gitlab/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/issued_gauge"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/service"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/web"
	"gorm.io/gorm"
)

type Daemon struct {
	database     *gorm.DB
	forge        face.GitLabClient
	guard        *peer.Guard
	gauge        *issued_gauge.Gauge
	service      *service.Service
	modelContext *model_context.Server
	web          *web.Server
	server       *server.Server
}
