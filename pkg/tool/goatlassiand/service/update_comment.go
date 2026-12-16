package service

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (s *Service) UpdateComment(
	x context.Context,
	key string,
	identifier string,
	body string,
) error {
	return s.jiraGuard.Write(
		x,
		func(y context.Context) error {
			return s.jira.UpdateComment(
				y,
				key,
				&jira.Comment{ID: identifier, Body: body},
			)
		},
	)
}
