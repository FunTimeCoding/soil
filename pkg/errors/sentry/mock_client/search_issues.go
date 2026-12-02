package mock_client

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/errors/sentry/page"
)

func (c *Client) SearchIssues(
	_ string,
	_ string,
	project string,
	_ int,
	_ string,
) (*page.Page[response.Issue], error) {
	c.issueSearchProject = project

	if c.Failure != nil {
		return nil, c.Failure
	}

	result := &page.Page[response.Issue]{}

	for _, i := range c.issues {
		if project == "" || i.Project.Identifier == project {
			result.Items = append(result.Items, *i)
		}
	}

	return result, nil
}
