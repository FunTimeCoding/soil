package daemon

func (d *Daemon) Close() {
	d.observer.Close()
	d.modelContext.Close()
	d.guard.Close()
	d.client.Close()
}
