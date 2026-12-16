package service

import "context"

func (s *Service) Transition(
	x context.Context,
	key string,
	transition string,
) error {
	return s.jiraGuard.Write(
		x,
		func(y context.Context) error {
			return s.jira.Transition(y, key, transition)
		},
	)
}
