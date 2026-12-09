package face

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue/option"
)

type JiraIssueClient interface {
	Issue(
		x context.Context,
		key string,
	) (*issue.Issue, error)
	MustIssue(
		x context.Context,
		key string,
	) *issue.Issue
	IssueLink(key string) string
	IssueOption(x context.Context) (*option.Issue, error)
	MustIssueOption(x context.Context) *option.Issue
	NewIssue(
		x context.Context,
		projectKey string,
		issueType string,
		summary string,
		description string,
	) (*jira.Issue, error)
	MustNewIssue(
		x context.Context,
		projectKey string,
		issueType string,
		summary string,
		description string,
	) *jira.Issue
	NewIssueUnverified(
		x context.Context,
		projectKey string,
		issueType string,
		summary string,
		description string,
	) (*jira.Issue, error)
	MustNewIssueUnverified(
		x context.Context,
		projectKey string,
		issueType string,
		summary string,
		description string,
	) *jira.Issue
	CreateNative(
		x context.Context,
		i *jira.Issue,
	) (*issue.Issue, error)
	MustCreateNative(
		x context.Context,
		i *jira.Issue,
	) *issue.Issue
	SaveNative(
		x context.Context,
		i *jira.Issue,
	) (*issue.Issue, error)
	MustSaveNative(
		x context.Context,
		i *jira.Issue,
	) *issue.Issue
	UpdateNative(
		x context.Context,
		i *jira.Issue,
	) error
	DeleteIssue(
		x context.Context,
		key string,
	) error
	SetField(
		x context.Context,
		i *jira.Issue,
		name string,
		value any,
	) error
	MustSetField(
		x context.Context,
		i *jira.Issue,
		name string,
		value any,
	)
	SetFieldMulti(
		x context.Context,
		projectKey string,
		issueType string,
		i *jira.Issue,
		fieldName string,
		valueNames []string,
	) error
	MustSetFieldMulti(
		x context.Context,
		projectKey string,
		issueType string,
		i *jira.Issue,
		fieldName string,
		valueNames []string,
	)
	Assign(
		x context.Context,
		key string,
		u *jira.User,
	) error
	Unassign(
		x context.Context,
		key string,
	) error
	MustUnassign(
		x context.Context,
		key string,
	)
	Transition(
		x context.Context,
		key string,
		transitionIdentifier string,
	) error
	MustTransition(
		x context.Context,
		key string,
		transitionIdentifier string,
	)
	Transitions(
		x context.Context,
		key string,
	) ([]jira.Transition, error)
	MustTransitions(
		x context.Context,
		key string,
	) []jira.Transition
	AddLink(
		x context.Context,
		link *jira.IssueLink,
	) error
	DeleteLink(
		x context.Context,
		identifier string,
	) error
	EpicIssues(
		x context.Context,
		name string,
	) ([]*issue.Issue, error)
	MustEpicIssues(
		x context.Context,
		name string,
	) []*issue.Issue
	WatchedIssues(x context.Context) ([]*issue.Issue, error)
	MustWatchedIssues(x context.Context) []*issue.Issue
	WatchedIssueKeys(x context.Context) ([]string, error)
}
