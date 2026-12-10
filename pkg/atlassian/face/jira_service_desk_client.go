package face

import (
	"context"
	"github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue/customer"
)

type JiraServiceDeskClient interface {
	CustomerInformation(x context.Context) (*models.InfoScheme, error)
	MustCustomerInformation(x context.Context) *models.InfoScheme
	CustomerIssues(
		x context.Context,
		all bool,
	) ([]*customer.Issue, error)
	MustCustomerIssues(
		x context.Context,
		all bool,
	) []*customer.Issue
	CreateCustomerIssue(
		x context.Context,
		desk int,
		requestType int,
		summary string,
		description string,
	) (*models.CustomerRequestScheme, error)
	MustCreateCustomerIssue(
		x context.Context,
		desk int,
		requestType int,
		summary string,
		description string,
	) *models.CustomerRequestScheme
	Desks(x context.Context) (*models.ServiceDeskPageScheme, error)
	MustDesks(x context.Context) *models.ServiceDeskPageScheme
	RequestTypes(
		x context.Context,
		desk int,
		group int,
	) (*models.ProjectRequestTypePageScheme, error)
	MustRequestTypes(
		x context.Context,
		desk int,
		group int,
	) *models.ProjectRequestTypePageScheme
}
