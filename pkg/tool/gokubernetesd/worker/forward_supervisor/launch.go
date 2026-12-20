package forward_supervisor

import "github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/port_forward"

func (s *Supervisor) Launch(
	f *port_forward.Forward,
	run func(),
) {
	s.mutex.Lock()
	s.forwards[f.Identifier] = f
	s.mutex.Unlock()
	s.running.Go(
		func() {
			run()
			s.mutex.Lock()

			if s.forwards[f.Identifier] == f {
				delete(s.forwards, f.Identifier)
			}

			s.mutex.Unlock()
		},
	)
}
