package daemon

import "github.com/funtimecoding/soil/pkg/relational"

func (d *Daemon) Close() {
	d.closeOnce.Do(
		func() {
			d.observer.Close()
			d.modelContext.Close()
			d.guard.Close()
			d.alertmanager.Close()
			relational.CloseMapper(d.database)
		},
	)
}
