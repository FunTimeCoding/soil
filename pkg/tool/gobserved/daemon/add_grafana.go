package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func (d *Daemon) addGrafana(
	o *option.Observe,
	i *observability_instance.Instance,
	l *logger.Logger,
	r face.Reporter,
) {
	c := o.Grafana(i)
	g := peer.New(
		join.Colon(constant.PeerName, i.Name),
		i.Grafana.Host,
		c,
		l,
		r,
	)
	s := dashboard.New(c, g, o.Dashboards[i.Name], i, l)
	d.dashboards.Add(i.Name, s)
	d.guards = append(d.guards, g)

	if i.Grafana.Writes() {
		d.clocks = append(
			d.clocks,
			operation_clock.New(
				constant.GrafanaSyncClock,
				s.Apply,
				l,
				r,
				constant.ApplyInterval,
			),
		)
	}
}
