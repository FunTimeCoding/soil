package child_process

func (p *Process) CurrentLog() ([]string, int) {
	return p.logger.Current()
}
