package child_process

import "context"

func (p *Process) Spawn(
	x context.Context,
	environment []string,
	exitHook func(supervisorStopped bool),
) bool {
	p.mutex.Lock()

	if p.handle != nil {
		p.mutex.Unlock()

		return false
	}

	go func() {
		supervisorStopped := p.run(x, environment)
		p.mutex.Unlock()

		if exitHook != nil {
			exitHook(supervisorStopped)
		}
	}()

	return true
}
