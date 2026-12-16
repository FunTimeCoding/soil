package service

func (s *Service) CollectsDependencies() bool {
	return s.dependency != nil
}
