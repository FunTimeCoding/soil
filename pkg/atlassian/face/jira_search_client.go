package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/basic/response"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

type JiraSearchClient interface {
	Search(
		x context.Context,
		query string,
		a ...any,
	) ([]*issue.Issue, error)
	MustSearch(
		x context.Context,
		query string,
		a ...any,
	) []*issue.Issue
	SearchFull(
		x context.Context,
		query string,
		a ...any,
	) ([]*issue.Issue, error)
	MustSearchFull(
		x context.Context,
		query string,
		a ...any,
	) []*issue.Issue
	SearchKeys(
		x context.Context,
		query string,
		a ...any,
	) ([]string, error)
	SearchLimit(
		x context.Context,
		limit int,
		query string,
		a ...any,
	) ([]*issue.Issue, error)
	MustSearchLimit(
		x context.Context,
		limit int,
		query string,
		a ...any,
	) []*issue.Issue
	SearchLimitFull(
		x context.Context,
		limit int,
		query string,
		a ...any,
	) ([]*issue.Issue, error)
	MustSearchLimitFull(
		x context.Context,
		limit int,
		query string,
		a ...any,
	) []*issue.Issue
	SearchV3(
		x context.Context,
		query string,
		a ...any,
	) ([]*response.Issue, error)
	MustSearchV3(
		x context.Context,
		query string,
		a ...any,
	) []*response.Issue
	SearchLimitV3(
		x context.Context,
		limit int,
		query string,
		a ...any,
	) ([]*response.Issue, error)
	MustSearchLimitV3(
		x context.Context,
		limit int,
		query string,
		a ...any,
	) []*response.Issue
}
