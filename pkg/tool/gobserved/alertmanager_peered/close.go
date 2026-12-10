package alertmanager_peered

func (p *Peered) Close() {
	p.alertmanagerGuard.Close()
	p.alertmanager.Close()
}
