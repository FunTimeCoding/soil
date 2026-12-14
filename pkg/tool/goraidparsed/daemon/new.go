package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/option"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/server"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/service"
)

func New(
	o *option.Parser,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	result := &Daemon{
		service: service.New(
			o.TopStats(o.ParserPath),
			o.TemplatePath,
			o.OutputPath,
			l,
		),
	}
	result.server = server.New(result.service, r, t)

	return result
}
