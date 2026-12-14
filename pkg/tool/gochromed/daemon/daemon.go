package daemon

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/service"
)

type Daemon struct {
	chromium     face.ChromiumClient
	guard        *peer.Guard
	service      *service.Service
	modelContext *model_context.Server
}
