package daemon

func (d *Daemon) Close() {
	d.observer.Close()

	for _, g := range d.guards {
		g.Close()
	}
}
