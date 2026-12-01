package mock_client

import (
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/failure"
)

type Client struct {
	failures    *failure.Failure
	boards      []*jira.Board
	projectKey  string
	projectName string
	issueType   string
	Issues      []*issue.Issue
	Failure     error
	Closed      int
}
