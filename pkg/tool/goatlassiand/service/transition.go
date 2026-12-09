package service

import "context"

func (s *Service) Transition(
	x context.Context,
	key string,
	transition string,
) error {
	return s.jiraGuard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.jira.Transition(y, key, transition)
		},
	)
}
