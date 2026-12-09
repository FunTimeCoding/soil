package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

func (c *Client) NewIssueUnverified(
	x context.Context,
	projectKey string,
	issueType string,
	summary string,
	description string,
) (*jira.Issue, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	user, e := c.User(x)

	if e != nil {
		return nil, e
	}

	result := issue.RawStub()
	result.Fields.Reporter = user
	result.Fields.Project = jira.Project{Key: projectKey}
	result.Fields.Type = jira.IssueType{Name: issueType}
	result.Fields.Summary = summary
	result.Fields.Description = description

	return result, nil
}
