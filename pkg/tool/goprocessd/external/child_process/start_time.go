package child_process

import "time"

func (p *Process) StartTime() time.Time {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	return p.started
}
