package mock_system

import "context"

func (s *System) Run(
	x context.Context,
	v ...string,
) (string, error) {
	if e := x.Err(); e != nil {
		return "", e
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	if e := s.failures[v[0]]; e != nil {
		return "", e
	}

	return s.outputs[v[0]], nil
}
