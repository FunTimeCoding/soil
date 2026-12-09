package service

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (s *Service) LinkIssues(
	x context.Context,
	key string,
	target string,
	linkType string,
) error {
	return s.jiraGuard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.jira.AddLink(
				y,
				&jira.IssueLink{
					Type:         jira.IssueLinkType{Name: linkType},
					OutwardIssue: &jira.Issue{Key: key},
					InwardIssue:  &jira.Issue{Key: target},
				},
			)
		},
	)
}
