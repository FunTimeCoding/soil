package service

import "context"

func (s *Service) ReconcileAll(x context.Context) []error {
	var result []error

	for _, hypervisor := range s.inventory.Names() {
		p, e := s.Reconcile(x, hypervisor, false, true)

		if e != nil {
			if !s.quietReconcile(hypervisor, e) {
				result = append(result, e)
			}

			continue
		}

		for _, c := range p.Changes {
			s.logger.Plain(
				"reconcile %s: %s %s -> %s",
				hypervisor,
				c.Name,
				c.Old,
				c.New,
			)
		}
	}

	return result
}
