package service

import "context"

func (s *Service) PollMonitor() []error {
	if e := s.RunMonitor(context.Background()); e != nil {
		return []error{e}
	}

	return nil
}
