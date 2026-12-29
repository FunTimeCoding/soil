package service

func (s *Service) signalReport() {
	select {
	case s.report <- struct{}{}:
	default:
	}
}
