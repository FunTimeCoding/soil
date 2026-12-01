package mock_client

import "github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"

func (c *Client) CreateCustomerIssue(
	_ int,
	_ int,
	_ string,
	_ string,
) (*models.CustomerRequestScheme, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return &models.CustomerRequestScheme{}, nil
}
