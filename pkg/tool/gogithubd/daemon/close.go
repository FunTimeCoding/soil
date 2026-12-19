package daemon

func (d *Daemon) Close() {
	d.observer.Close()
	d.guard.Close()
	d.client.Close()
}
