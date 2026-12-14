package daemon

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd/service"
	"sync"
)

type Daemon struct {
	client       face.FirefoxClient
	service      *service.Service
	modelContext *model_context.Server
	closeOnce    sync.Once
}
