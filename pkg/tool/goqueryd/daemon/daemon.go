package daemon

import (
	"database/sql"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	queryd "github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/server"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/service"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/web"
	"sync"
)

type Daemon struct {
	database     *sql.DB
	embedder     face.ReachableEmbedder
	guard        *peer.Guard
	reranker     queryd.Reranker
	counter      queryd.EmbedCounter
	service      *service.Service
	modelContext *model_context.Server
	web          *web.Server
	clock        *operation_clock.Clock
	closeOnce    sync.Once
	server       *server.Server
}
