package daemon

import (
	"github.com/funtimecoding/soil/pkg/openbao/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/server"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/service"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/worker/seal_observer"
)

type Daemon struct {
	client       face.OpenbaoClient
	guard        *peer.Guard
	service      *service.Service
	modelContext *model_context.Server
	observer     *seal_observer.Observer
	server       *server.Server
}
