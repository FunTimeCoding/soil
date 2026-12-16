package dependency

func (d *Dependency) Key() [2]string {
	return [2]string{d.Job, d.Peer}
}
