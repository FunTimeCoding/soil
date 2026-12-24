package daemon

import "github.com/funtimecoding/soil/pkg/relational"

func (d *Daemon) Close() {
	d.closeOnce.Do(
		func() {
			d.modelContext.Close()
			d.observer.Close()
			d.dependencies.Close()
			d.powerStates.Close()

			if d.restClock != nil {
				d.restClock.Close()
			}

			d.netboxGuard.Close()

			for _, g := range d.guards {
				g.Close()
			}

			d.netbox.Close()

			for _, p := range d.peers {
				p.Close()
			}

			relational.CloseMapper(d.database)
		},
	)
}
