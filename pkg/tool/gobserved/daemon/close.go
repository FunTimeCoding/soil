package daemon

func (d *Daemon) Close() {
	for _, c := range d.clocks {
		c.Close()
	}

	for _, g := range d.guards {
		g.Close()
	}

	d.alertmanager.Close()
	d.prometheus.Close()
}
