package mock_client

import "github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"

func (c *Client) RequestTypes(
	_ int,
	_ int,
) (*models.ProjectRequestTypePageScheme, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return &models.ProjectRequestTypePageScheme{}, nil
}
