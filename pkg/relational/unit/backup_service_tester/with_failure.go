package backup_service_tester

func (s *Service) WithFailure(
	instance string,
	e error,
) *Service {
	s.failures[instance] = e

	return s
}
