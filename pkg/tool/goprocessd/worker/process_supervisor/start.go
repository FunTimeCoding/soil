package process_supervisor

import "context"

func (s *Supervisor) Start(x context.Context) {
	for _, p := range s.snapshotProcesses() {
		s.spawn(p)
	}
}
