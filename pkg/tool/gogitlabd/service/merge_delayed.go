package service

import "context"

func (s *Service) MergeDelayed(x context.Context) []error {
	var failures []error

	for _, r := range s.delayedRequests() {
		merged, e := s.mergeAged(x, r)

		if e != nil {
			failures = append(failures, e)
		}

		if merged {
			break
		}
	}

	return failures
}
