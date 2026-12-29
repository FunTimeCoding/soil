package service

func (s *Service) ReportSignal() <-chan struct{} {
	return s.report
}
