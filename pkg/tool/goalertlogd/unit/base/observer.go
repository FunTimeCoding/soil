package base

import "github.com/funtimecoding/soil/pkg/tool/goalertlogd/worker/alert_observer"

func (s *Server) Observer() *alert_observer.Observer {
	s.t.Helper()

	for _, w := range s.Daemon().Workers() {
		if result, okay := w.(*alert_observer.Observer); okay {
			return result
		}
	}

	s.t.Fatal("daemon hands out no observer")

	return nil
}
