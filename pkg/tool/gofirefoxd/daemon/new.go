package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd/option"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd/service"
)

func New(
	o *option.Firefox,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	c := o.Client()
	s := service.New(c, o.DownloadDirectory)

	return &Daemon{
		client:       c,
		service:      s,
		modelContext: model_context.New(s, r, t, l),
	}
}
