package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/option"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/service"
	"github.com/funtimecoding/soil/pkg/worker"
)

func New(
	o *option.Grafana,
	l *logger.Logger,
	r face.Reporter,
) *Daemon {
	c := o.Client()
	g := peer.New(constant.PeerName, o.Locator.Address(), c, l, r)
	s := service.New(c, g, o.Dashboards, l)

	return &Daemon{
		service: s,
		guard:   g,
		clock:   worker.New(s.Apply, l, r, constant.ApplyInterval),
	}
}
