package service

import "context"

func (s *Service) DeleteComment(
	x context.Context,
	key string,
	identifier string,
) error {
	return s.jiraGuard.Write(
		x,
		func(y context.Context) error {
			return s.jira.DeleteComment(y, key, identifier)
		},
	)
}
