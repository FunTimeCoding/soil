package process_supervisor

import "context"

func (s *Supervisor) ReloadEnvironment(x context.Context) error {
	s.commandMutex.Lock()
	defer s.commandMutex.Unlock()

	return s.environment.Load(x, s.envrcPath)
}
