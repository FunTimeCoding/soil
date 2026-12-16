package daemon

func (d *Daemon) Close() {
	d.pruner.Close()
	d.modelContext.Close()
	d.pool.Close()
}
