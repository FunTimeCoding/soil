package base

import "github.com/funtimecoding/soil/pkg/tool/gosecretd/worker/seal_observer"

func (s *Server) Observer() *seal_observer.Observer {
	s.t.Helper()

	for _, w := range s.Daemon().Workers() {
		if result, okay := w.(*seal_observer.Observer); okay {
			return result
		}
	}

	s.t.Fatal("daemon hands out no seal observer")

	return nil
}
