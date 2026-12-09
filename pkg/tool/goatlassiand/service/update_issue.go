package service

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/types/issue_update"
	"github.com/trivago/tgo/tcontainer"
)

func (s *Service) UpdateIssue(
	x context.Context,
	key string,
	summary string,
	description string,
	assignee string,
	reporter string,
	labels []string,
	fields map[string]any,
) (*issue_update.Update, error) {
	if summary == "" &&
		description == "" &&
		assignee == "" &&
		reporter == "" &&
		labels == nil &&
		len(fields) == 0 {
		return nil, not_selected.Format("no fields to update")
	}

	before, e := s.Issue(x, key)

	if e != nil {
		return nil, fmt.Errorf("read issue before update: %w", e)
	}

	raw := issue.Raw(key)
	raw.Fields.Unknowns = make(tcontainer.MarshalMap)

	if summary != "" {
		raw.Fields.Summary = summary
	}

	if description != "" {
		raw.Fields.Description = description
	}

	if reporter != "" {
		user, f := s.ResolveUser(x, reporter)

		if f != nil {
			return nil, f
		}

		raw.Fields.Reporter = user
	}

	if labels != nil {
		raw.Fields.Labels = labels
	}

	customFieldNames, g := s.applyFields(x, raw, fields)

	if g != nil {
		return nil, g
	}

	hasFieldChanges := summary != "" ||
		description != "" ||
		reporter != "" ||
		labels != nil ||
		len(fields) > 0
	w := context.WithoutCancel(x)

	if hasFieldChanges {
		if h := s.jiraGuard.Attempt(
			w,
			func(y context.Context) error { return s.jira.UpdateNative(y, raw) },
		); h != nil {
			return nil, h
		}
	}

	if assignee != "" {
		user, i := s.ResolveUser(x, assignee)

		if i != nil {
			return nil, i
		}

		if j := s.jiraGuard.Attempt(
			w,
			func(y context.Context) error { return s.jira.Assign(y, key, user) },
		); j != nil {
			return nil, j
		}
	}

	after, k := s.Issue(x, key)

	if k != nil {
		return nil, fmt.Errorf("read issue after update: %w", k)
	}

	return issue_update.New(before, after, customFieldNames), nil
}
