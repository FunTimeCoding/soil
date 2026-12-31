package service

func (s *Service) Publishes() bool {
	return s.publisher != nil
}
