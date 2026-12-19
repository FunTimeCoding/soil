package service

func (s *Service) MarkRead(session string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.store.MarkRead(session)
}
