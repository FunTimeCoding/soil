package daemon

import "github.com/funtimecoding/soil/pkg/relational"

func (d *Daemon) Close() {
	for _, c := range d.clocks {
		c.Close()
	}

	for _, g := range d.guards {
		g.Close()
	}

	d.modelContext.Close()
	d.alertmanager.Close()
	d.prometheus.Close()
	d.loki.Close()

	if d.verifier != nil {
		d.verifier.Close()
	}

	relational.CloseMapper(d.database)
}
