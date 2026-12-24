package service

import "context"

func (s *Service) SetParent(
	x context.Context,
	identifier int64,
	parentIdentifier *int64,
) error {
	return s.store.SetParent(x, identifier, parentIdentifier)
}
