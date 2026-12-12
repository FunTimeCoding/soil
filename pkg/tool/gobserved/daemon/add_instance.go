package daemon

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
)

func (d *Daemon) addInstance(
	o *option.Observe,
	i *instance.Instance,
	l *logger.Logger,
	r face.Reporter,
) {
	if i.Prometheus != nil {
		p, e := d.prometheus.Client(i.Name)
		errors.PanicOnError(e)
		d.pooled = append(d.pooled, p.Guard())
	}

	if i.Alertmanager != nil {
		a, e := d.alertmanager.Client(i.Name)
		errors.PanicOnError(e)
		d.pooled = append(d.pooled, a.AlertmanagerGuard())
	}

	if i.Loki != nil {
		k, e := d.loki.Client(i.Name)
		errors.PanicOnError(e)
		d.pooled = append(d.pooled, k.Guard())
	}

	if i.Grafana != nil {
		d.addGrafana(o, i, l, r)
	}
}
