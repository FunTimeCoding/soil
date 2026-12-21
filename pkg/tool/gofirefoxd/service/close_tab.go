package service

import "context"

func (s *Service) CloseTab(x context.Context, identifier int) error {
	return s.client.CloseTab(x, identifier)
}
