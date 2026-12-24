package system

import "context"

func (s *Service) Delete(x context.Context, name string) error {
	v, e := s.store.System(x, name)

	if e != nil {
		return e
	}

	if f := s.store.DeleteSystem(x, v); f != nil {
		return f
	}

	s.forget(name)

	return nil
}
