package service

import "context"

func (s *Service) Comment(
	x context.Context,
	key string,
	body string,
) error {
	return s.jiraGuard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error { return s.jira.Comment(y, key, body) },
	)
}
