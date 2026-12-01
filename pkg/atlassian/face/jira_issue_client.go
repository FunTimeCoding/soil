package face

import (
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue/option"
)

type JiraIssueClient interface {
	Issue(key string) (*issue.Issue, error)
	MustIssue(key string) *issue.Issue
	IssueV3(key string) error
	IssueLink(key string) string
	IssueOption() (*option.Issue, error)
	MustIssueOption() *option.Issue
	NewIssue(
		projectKey string,
		issueType string,
		summary string,
		description string,
	) (*jira.Issue, error)
	MustNewIssue(
		projectKey string,
		issueType string,
		summary string,
		description string,
	) *jira.Issue
	NewIssueUnverified(
		projectKey string,
		issueType string,
		summary string,
		description string,
	) (*jira.Issue, error)
	MustNewIssueUnverified(
		projectKey string,
		issueType string,
		summary string,
		description string,
	) *jira.Issue
	CreateNative(i *jira.Issue) (*issue.Issue, error)
	MustCreateNative(i *jira.Issue) *issue.Issue
	SaveNative(i *jira.Issue) (*issue.Issue, error)
	MustSaveNative(i *jira.Issue) *issue.Issue
	UpdateNative(i *jira.Issue) error
	DeleteIssue(key string) error
	SetField(
		i *jira.Issue,
		name string,
		value any,
	) error
	MustSetField(
		i *jira.Issue,
		name string,
		value any,
	)
	SetFieldMulti(
		projectKey string,
		issueType string,
		i *jira.Issue,
		fieldName string,
		valueNames []string,
	) error
	MustSetFieldMulti(
		projectKey string,
		issueType string,
		i *jira.Issue,
		fieldName string,
		valueNames []string,
	)
	Assign(
		key string,
		u *jira.User,
	) error
	Unassign(key string) error
	MustUnassign(key string)
	Transition(
		key string,
		transitionIdentifier string,
	) error
	MustTransition(
		key string,
		transitionIdentifier string,
	)
	Transitions(key string) ([]jira.Transition, error)
	MustTransitions(key string) []jira.Transition
	AddLink(link *jira.IssueLink) error
	DeleteLink(identifier string) error
	EpicIssues(name string) ([]*issue.Issue, error)
	MustEpicIssues(name string) []*issue.Issue
	WatchedIssues() ([]*issue.Issue, error)
	MustWatchedIssues() []*issue.Issue
	WatchedIssueKeys() ([]string, error)
}
