package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/option"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/server"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/service"
)

func New(
	o *option.Sublime,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	c := o.Source()
	g := peer.New(constant.SublimePeer, c.Address(), c, l, r).WithApplication()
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
