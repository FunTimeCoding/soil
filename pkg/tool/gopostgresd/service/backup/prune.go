package backup

import "context"

func (s *Service) Prune(x context.Context) []error {
	var result []error
	at := s.clock().UTC()

	for _, i := range s.inventory.Instances {
		if e := x.Err(); e != nil {
			return append(result, e)
		}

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
