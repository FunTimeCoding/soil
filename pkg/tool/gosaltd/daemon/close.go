package daemon

import "github.com/funtimecoding/soil/pkg/relational"

func (d *Daemon) Close() {
	d.closeOnce.Do(
		func() {
			d.modelContext.Close()
			d.runner.Close()
			<-d.runner.Finished()
			d.guard.Close()
			d.salt.Close()
			d.success.Close()
			d.reaper.Close()
			relational.CloseMapper(d.database)
		},
	)
}
