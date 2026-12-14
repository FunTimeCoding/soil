package daemon

import "github.com/funtimecoding/soil/pkg/relational"

func (d *Daemon) Close() {
	d.watcher.Close()
	d.sweeper.Close()
	d.blanks.Close()
	d.modelContext.Close()

	if d.credential != nil {
		d.messages.Close()
		d.credentialGuard.Close()
		d.credential.Close()
	}

	d.guard.Close()
	d.client.Close()
	relational.CloseMapper(d.database)
}
