package service

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Transitions(
	x context.Context,
	key string,
) ([]jira.Transition, error) {
	return peer.Guarded(
		x,
		s.jiraGuard,
		func(y context.Context) ([]jira.Transition, error) {
			return s.jira.Transitions(y, key)
		},
	)
}
