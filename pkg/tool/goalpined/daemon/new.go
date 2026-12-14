package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goalpined/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goalpined/option"
	"github.com/funtimecoding/soil/pkg/tool/goalpined/server"
	"github.com/funtimecoding/soil/pkg/tool/goalpined/service"
)

func New(
	o *option.Alpine,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	s := service.New(o.PackageRoot, o.KeyDirectory, o.SignatureKey, o.Indexer())
	result := &Daemon{
		service:      s,
		modelContext: model_context.New(s, r, t, l),
		packageRoot:  o.PackageRoot,
	}
	result.server = server.New(result.service, r, t)

	return result
}
