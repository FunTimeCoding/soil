package daemon

import "github.com/funtimecoding/soil/pkg/relational"

func (d *Daemon) Close() {
	d.closeOnce.Do(
		func() {
			d.collector.Close()
			d.modelContext.Close()
			relational.CloseMapper(d.database)
		},
	)
}
