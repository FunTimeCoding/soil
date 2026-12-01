package face

import (
	"github.com/funtimecoding/soil/pkg/atlassian/jira/basic/response"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

type JiraSearchClient interface {
	Search(
		query string,
		a ...any,
	) ([]*issue.Issue, error)
	MustSearch(
		query string,
		a ...any,
	) []*issue.Issue
	SearchFull(
		query string,
		a ...any,
	) ([]*issue.Issue, error)
	MustSearchFull(
		query string,
		a ...any,
	) []*issue.Issue
	SearchKeys(
		query string,
		a ...any,
	) ([]string, error)
	SearchLimit(
		limit int,
		query string,
		a ...any,
	) ([]*issue.Issue, error)
	MustSearchLimit(
		limit int,
		query string,
		a ...any,
	) []*issue.Issue
	SearchLimitFull(
		limit int,
		query string,
		a ...any,
	) ([]*issue.Issue, error)
	MustSearchLimitFull(
		limit int,
		query string,
		a ...any,
	) []*issue.Issue
	SearchV3(
		query string,
		a ...any,
	) ([]*response.Issue, error)
	MustSearchV3(
		query string,
		a ...any,
	) []*response.Issue
	SearchLimitV3(
		limit int,
		query string,
		a ...any,
	) ([]*response.Issue, error)
	MustSearchLimitV3(
		limit int,
		query string,
		a ...any,
	) []*response.Issue
}
