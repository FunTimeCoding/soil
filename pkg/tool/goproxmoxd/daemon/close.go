package daemon

func (d *Daemon) Close() {
	d.observer.Close()
	d.modelContext.Close()

	if d.netbox != nil {
		d.reconcile.Close()
		d.netboxGuard.Close()
		d.netbox.Close()
	}

	d.shells.Close()
	d.pool.Close()
}
