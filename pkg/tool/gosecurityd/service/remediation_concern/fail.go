package remediation_concern

func (s *Service) fail(e error) []error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.reason = e.Error()

	return []error{e}
}
