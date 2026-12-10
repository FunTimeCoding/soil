package jira

import (
	"context"
	"github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/integers"
)

func (c *Client) CreateCustomerIssue(
	x context.Context,
	desk int,
	requestType int,
	summary string,
	description string,
) (*models.CustomerRequestScheme, error) {
	result, _, e := c.service.Request.Create(
		x,
		&models.CreateCustomerRequestPayloadScheme{
			ServiceDeskID: integers.ToString(desk),
			RequestTypeID: integers.ToString(requestType),
			RequestFieldValues: map[string]any{
				constant.JiraSummaryField:     summary,
				constant.JiraDescriptionField: description,
			},
		},
	)

	return result, e
}
