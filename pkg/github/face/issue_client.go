package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/issue"
	"github.com/funtimecoding/soil/pkg/github/pull_request"
	"github.com/google/go-github/v93/github"
)

type IssueClient interface {
	BranchRequest(
		x context.Context,
		owner string,
		repository string,
		branch string,
	) (*pull_request.Request, error)
	FindBranchRequest(
		x context.Context,
		owner string,
		repository string,
		branch string,
	) (*pull_request.Request, bool, error)
	Issues(x context.Context) ([]*issue.Issue, error)
	MustBranchRequest(
		x context.Context,
		owner string,
		repository string,
		branch string,
	) *pull_request.Request
	MustProjectIssues(
		x context.Context,
		owner string,
		name string,
	) []*github.Issue
	MustPullRequests(
		x context.Context,
		owner string,
		name string,
	) []*github.PullRequest
	OpenUserIssues(x context.Context) ([]*issue.Issue, error)
	ProjectIssues(
		x context.Context,
		owner string,
		name string,
	) ([]*github.Issue, error)
	PullRequests(
		x context.Context,
		owner string,
		name string,
	) ([]*github.PullRequest, error)
	SearchIssue(
		x context.Context,
		query string,
		a ...any,
	) ([]*issue.Issue, error)
}
