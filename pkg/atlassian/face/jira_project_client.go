package face

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

type JiraProjectClient interface {
	Project(
		x context.Context,
		key string,
	) (*jira.Project, error)
	Projects(x context.Context) (*jira.ProjectList, error)
	User(x context.Context) (*jira.User, error)
	MustUser(x context.Context) *jira.User
	FindUsers(
		x context.Context,
		query string,
	) ([]jira.User, error)
}
