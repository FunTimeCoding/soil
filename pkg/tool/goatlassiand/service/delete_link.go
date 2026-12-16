package service

import "context"

func (s *Service) DeleteLink(
	x context.Context,
	identifier string,
) error {
	return s.jiraGuard.Write(
		x,
		func(y context.Context) error { return s.jira.DeleteLink(y, identifier) },
	)
}
