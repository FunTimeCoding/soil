package daemon

func (d *Daemon) Close() {
	d.watcher.Close()
	d.clock.Close()
	d.guard.Close()
	d.raid.Close()
}
