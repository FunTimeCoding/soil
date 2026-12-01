package face

import "github.com/andygrunwald/go-jira"

type JiraProjectClient interface {
	Project(key string) (*jira.Project, error)
	MustProject(key string) *jira.Project
	Projects() (*jira.ProjectList, error)
	MustProjects() *jira.ProjectList
	User() (*jira.User, error)
	MustUser() *jira.User
	FindUsers(query string) ([]jira.User, error)
}
