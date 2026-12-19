package daemon

func (d *Daemon) Close() {
	d.observer.Close()

	for _, t := range d.targets {
		t.Close()
	}
}
