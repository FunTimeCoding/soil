package jira

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue/option"
)

func (c *Client) IssueOption(x context.Context) (*option.Issue, error) {
	c.optionMutex.Lock()
	defer c.optionMutex.Unlock()

	if c.issueOption != nil {
		return c.issueOption, nil
	}

	m, e := c.FieldMap(x)

	if e != nil {
		return nil, e
	}

	var keys []string

	if c.watchedIssues {
		k, f := c.WatchedIssueKeys(x)

		if f != nil {
			return nil, f
		}

		keys = k
	}

	o := option.New(c.locator, c.user, keys, c.closedStatus, m)
	o.Verbose = c.verbose
	o.WatchedLoaded = c.watchedIssues
	c.issueOption = o

	return c.issueOption, nil
}
