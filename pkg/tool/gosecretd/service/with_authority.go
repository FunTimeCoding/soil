package service

func (s *Service) WithAuthority(mount string) *Service {
	s.mount = mount

	return s
}
