package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSetFieldMulti(
	x context.Context,
	projectKey string,
	issueType string,
	i *jira.Issue,
	fieldName string,
	valueNames []string,
) {
	errors.PanicOnError(
		c.SetFieldMulti(x, projectKey, issueType, i, fieldName, valueNames),
	)
}
