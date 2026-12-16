package service

import "context"

func (s *Service) PollMonitor(x context.Context) []error {
	if e := s.RunMonitor(x); e != nil {
		return []error{e}
	}

	return nil
}
