package service

import "context"

func (s *Service) HiddenIdentifiers(x context.Context) (map[int64]bool, error) {
	if s.hiddenTag == "" {
		return map[int64]bool{}, nil
	}

	return s.store.ListTagIdentifiers(x, s.hiddenTag)
}
