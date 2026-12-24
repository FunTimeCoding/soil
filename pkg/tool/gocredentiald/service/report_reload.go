package service

func (s *Service) reportReload(e error) {
	at := modified(s.path)

	if s.reported && at.Equal(s.reportTime) {
		return
	}

	s.reported = true
	s.reportTime = at
	s.logger.Structured("database reload failed", "error", e)
	s.reporter.CaptureException(e)
}
