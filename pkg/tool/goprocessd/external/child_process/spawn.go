package child_process

import "context"

func (p *Process) Spawn(
	x context.Context,
	environment []string,
	onExit func(supervisorStopped bool),
) bool {
	p.mutex.Lock()

	if p.handle != nil {
		p.mutex.Unlock()

		return false
	}

	go func() {
		supervisorStopped := p.run(x, environment)
		p.mutex.Unlock()

		if onExit != nil {
			onExit(supervisorStopped)
		}
	}()

	return true
}
