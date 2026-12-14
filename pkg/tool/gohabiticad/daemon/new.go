package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/constant"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/option"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/server"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/service"
)

func New(
	o *option.Habitica,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	c := o.Source()
	g := peer.New(constant.HabiticaPeer, o.Host, c, l, r)
	s := service.New(c, g)
	result := &Daemon{
		client:       c,
		guard:        g,
		service:      s,
		modelContext: model_context.New(s, r, t, l),
	}
	result.server = server.New(result.service, r, t)

	return result
}
