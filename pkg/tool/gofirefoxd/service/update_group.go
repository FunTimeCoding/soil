package service

import "context"

func (s *Service) UpdateGroup(
	x context.Context,
	groupIdentifier int,
	title string,
	color string,
) error {
	return s.client.UpdateGroup(x, groupIdentifier, title, color, nil)
}
