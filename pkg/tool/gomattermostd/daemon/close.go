package daemon

import "github.com/funtimecoding/soil/pkg/relational"

func (d *Daemon) Close() {
	d.closeOnce.Do(
		func() {
			for _, c := range d.clocks {
				c.Close()
			}

			if d.topics != nil {
				d.topics.Close()
			}

			d.modelContext.Close()

			if d.watcher != nil {
				d.watcher.Close()
				d.rosterGuard.Close()
				d.connector.Close()
			}

			d.guard.Close()
			d.mattermost.Close()
			relational.CloseMapper(d.database)
		},
	)
}
