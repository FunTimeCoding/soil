package base

import "github.com/funtimecoding/soil/pkg/errors"

func (s *Stack) Stop() {
	if s.process == nil {
		return
	}

	errors.Log(s.process.Kill())
	s.process = nil
}
