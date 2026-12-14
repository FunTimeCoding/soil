package daemon

func (d *Daemon) Close() {
	d.closeOnce.Do(
		func() {
			d.modelContext.Close()
			d.client.Close()
		},
	)
}
