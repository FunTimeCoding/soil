package child_process

func (p *Process) ClearLog() {
	p.logger.Clear()
}
