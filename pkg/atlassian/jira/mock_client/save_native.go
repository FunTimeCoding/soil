package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) SaveNative(
	_ context.Context,
	i *jira.Issue,
) (*issue.Issue, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	for k, existing := range c.Issues {
		if existing.Key == i.Key {
			saved := *i
			result := issue.New(&saved, issue.FixtureOption())
			c.Issues[k] = result

			return result, nil
		}
	}

	return nil, not_found.New("issue", i.Key)
}
