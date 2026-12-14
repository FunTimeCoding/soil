package daemon

func (d *Daemon) Close() {
	d.modelContext.Close()
	d.pool.Close()
}
