package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	microsoftConstant "github.com/funtimecoding/soil/pkg/microsoft/constant"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gographd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gographd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gographd/option"
	"github.com/funtimecoding/soil/pkg/tool/gographd/service"
)

func New(
	o *option.Server,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	c := o.Source()
	g := peer.New(constant.GraphPeer, microsoftConstant.GraphHost, c, l, r)
	s := service.New(c, g)

	return &Daemon{
		client:       c,
		guard:        g,
		service:      s,
		modelContext: model_context.New(s, r, t, l),
	}
}
