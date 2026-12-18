package service

func (s *Service) Resume() error {
	return s.runner.Resume()
}
