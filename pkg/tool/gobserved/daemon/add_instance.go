package daemon

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func (d *Daemon) addInstance(
	o *option.Observe,
	i *observability_instance.Instance,
	l *logger.Logger,
	r face.Reporter,
) {
	if i.Prometheus != nil {
		p, e := d.prometheus.Client(i.Name)
		errors.Panic(e)
		d.pooled = append(d.pooled, p.Guard())
	}

	if i.Alertmanager != nil {
		a, e := d.alertmanager.Client(i.Name)
		errors.Panic(e)
		d.pooled = append(d.pooled, a.Guard())
	}

	if i.Loki != nil {
		k, e := d.loki.Client(i.Name)
		errors.Panic(e)
		d.pooled = append(d.pooled, k.Guard())
	}

	if i.Grafana != nil {
		d.addGrafana(o, i, l, r)
	}
}
