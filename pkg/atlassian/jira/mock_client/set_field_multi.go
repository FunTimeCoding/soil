package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) SetFieldMulti(
	x context.Context,
	projectKey string,
	issueType string,
	i *jira.Issue,
	fieldName string,
	valueNames []string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return e
	}

	valid, e := c.CustomFieldValues(x, projectKey, issueType, fieldName)

	if e != nil {
		return e
	}

	if len(valid) == 0 {
		return not_found.Format(
			"project %s type %s field %s has no values",
			projectKey,
			issueType,
			fieldName,
		)
	}

	return c.SetField(x, i, fieldName, valueNames)
}
