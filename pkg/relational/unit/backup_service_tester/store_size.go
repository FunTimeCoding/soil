package backup_service_tester

import "context"

func (s *Service) StoreSize(
	_ context.Context,
	instance string,
) (int64, error) {
	if e := s.failures[instance]; e != nil {
		return 0, e
	}

	return 1024, nil
}
