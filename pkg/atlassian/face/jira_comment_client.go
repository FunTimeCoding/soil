package face

import (
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

type JiraCommentClient interface {
	Comment(
		key string,
		body string,
	) error
	MustComment(
		key string,
		body string,
	)
	UpdateComment(
		key string,
		comment *jira.Comment,
	) error
	DeleteComment(
		key string,
		identifier string,
	) error
	FillComments(v []*issue.Issue) error
	MustFillComments(v []*issue.Issue)
}
