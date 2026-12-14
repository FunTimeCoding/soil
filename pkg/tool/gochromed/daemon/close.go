package daemon

func (d *Daemon) Close() {
	d.modelContext.Close()
	d.guard.Close()
	d.chromium.Close()
}
