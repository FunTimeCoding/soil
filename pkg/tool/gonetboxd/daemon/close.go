package daemon

import "github.com/funtimecoding/soil/pkg/relational"

func (d *Daemon) Close() {
	d.closeOnce.Do(
		func() {
			if d.observer != nil {
				d.observer.Close()
			}

			d.modelContext.Close()
			d.guard.Close()
			d.client.Close()
			relational.CloseMapper(d.database)
		},
	)
}
