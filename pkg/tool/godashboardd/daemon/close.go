package daemon

import "github.com/funtimecoding/soil/pkg/relational"

func (d *Daemon) Close() {
	d.closeOnce.Do(
		func() {
			d.prometheusGuard.Close()
			d.prometheus.Close()
			d.concern.Close()
			relational.CloseMapper(d.database)
		},
	)
}
