package service

import "context"

func (s *Service) NavigateBack(x context.Context, identifier int) error {
	return s.client.NavigateBack(x, identifier)
}
