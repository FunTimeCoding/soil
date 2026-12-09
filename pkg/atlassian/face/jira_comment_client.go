package face

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

type JiraCommentClient interface {
	Comment(
		x context.Context,
		key string,
		body string,
	) error
	MustComment(
		x context.Context,
		key string,
		body string,
	)
	UpdateComment(
		x context.Context,
		key string,
		comment *jira.Comment,
	) error
	DeleteComment(
		x context.Context,
		key string,
		identifier string,
	) error
	FillComments(
		x context.Context,
		v []*issue.Issue,
	) error
	MustFillComments(
		x context.Context,
		v []*issue.Issue,
	)
}
