package service

import "context"

func (s *Service) AddPageComment(
	x context.Context,
	identifier string,
	body string,
) error {
	return s.confluenceGuard.Write(
		x,
		func(y context.Context) error {
			return s.confluence.AddComment(y, identifier, body)
		},
	)
}
