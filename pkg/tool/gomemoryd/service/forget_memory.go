package service

import "context"

func (s *Service) ForgetMemory(
	x context.Context,
	identifier int64,
	source string,
) error {
	m, e := s.store.GetMemory(x, identifier)

	if e != nil {
		return e
	}

	if e = s.store.ForgetMemory(x, identifier, source, s.clock()); e != nil {
		return e
	}

	s.report(
		s.projection(ScopeCollection(m.Scope)).Delete(
			context.WithoutCancel(x),
			memoryPath(identifier),
		),
	)

	return nil
}
