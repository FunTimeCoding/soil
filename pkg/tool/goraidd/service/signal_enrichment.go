package service

func (s *Service) signalEnrichment() {
	select {
	case s.enrichment <- struct{}{}:
	default:
	}
}
