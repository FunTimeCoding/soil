package service

import "context"

func (s *Service) DeleteIssue(
	x context.Context,
	identifier string,
) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.client.DeleteIssue(y, s.organization, identifier)
		},
	)
}
