package service

func (s *Service) EnrichmentSignal() <-chan struct{} {
	return s.enrichment
}
