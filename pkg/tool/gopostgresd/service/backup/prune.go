package backup

func (s *Service) Prune() []error {
	var result []error
	at := s.clock().UTC()

	for _, i := range s.inventory.Instances {
		pruned, e := s.store.Prune(i.Name, at)

		if e != nil {
			result = append(result, e)
		}

		for _, name := range pruned {
			s.logger.Plain("prune %s backup %s", i.Name, name)
		}
	}

	return result
}
