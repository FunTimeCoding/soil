package service

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/trivago/tgo/tcontainer"
)

func (s *Service) CreateIssue(
	x context.Context,
	project string,
	issueType string,
	summary string,
	description string,
	assignee string,
	labels []string,
	fields map[string]any,
) (*issue.Issue, error) {
	raw := issue.RawStub()
	raw.Fields.Unknowns = make(tcontainer.MarshalMap)
	reporter, e := peer.Guarded(x, s.jiraGuard, s.jira.User)

	if e != nil {
		return nil, e
	}

	raw.Fields.Reporter = reporter
	raw.Fields.Project.Key = project
	raw.Fields.Type.Name = issueType
	raw.Fields.Summary = summary
	raw.Fields.Description = description
	raw.Fields.Labels = labels

	if _, f := s.applyFields(x, raw, fields); f != nil {
		return nil, f
	}

	var user *jira.User

	if assignee != "" {
		var h error
		user, h = s.ResolveUser(x, assignee)

		if h != nil {
			return nil, h
		}
	}

	w := context.WithoutCancel(x)
	created, g := peer.Guarded(
		w,
		s.jiraGuard,
		func(y context.Context) (*issue.Issue, error) {
			return s.jira.CreateNative(y, raw)
		},
	)

	if g != nil {
		return nil, g
	}

	if assignee == "" {
		return created, nil
	}

	if i := s.jiraGuard.Attempt(
		w,
		func(y context.Context) error {
			return s.jira.Assign(y, created.Key, user)
		},
	); i != nil {
		return nil, i
	}

	return s.Issue(x, created.Key)
}
