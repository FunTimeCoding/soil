package service

func (s *Service) NotifyDebounced() {
	s.notifier.NotifyDebounced()
}
