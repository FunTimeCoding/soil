package service

import "context"

func (s *Service) ForgetMemory(
	x context.Context,
	identifier int64,
	source string,
) error {
	m, e := s.store.GetMemory(identifier)

	if e != nil {
		return e
	}

	if e = s.store.ForgetMemory(identifier, source, s.clock()); e != nil {
		return e
	}

	s.report(s.unindex(x, m.Scope, identifier))

	return nil
}
