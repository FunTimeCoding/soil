package service

import "context"

func (s *Service) DeleteLink(
	x context.Context,
	identifier string,
) error {
	return s.jiraGuard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error { return s.jira.DeleteLink(y, identifier) },
	)
}
