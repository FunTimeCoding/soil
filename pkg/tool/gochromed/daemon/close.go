package daemon

func (d *Daemon) Close() {
	d.guard.Close()
	d.chromium.Close()
}
