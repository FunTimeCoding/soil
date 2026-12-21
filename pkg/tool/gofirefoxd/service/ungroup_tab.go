package service

import "context"

func (s *Service) UngroupTab(x context.Context, identifier int) error {
	return s.client.UngroupTab(x, identifier)
}
