package daemon

func (d *Daemon) Close() {
	d.modelContext.Close()
	d.pool.Close()

	if d.netbox == nil {
		return
	}

	d.promoter.Close()
	d.netboxGuard.Close()
	d.netbox.Close()
}
