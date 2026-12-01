package face

import (
	"github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue/customer"
)

type JiraServiceDeskClient interface {
	CustomerInformation() (*models.InfoScheme, error)
	MustCustomerInformation() *models.InfoScheme
	CustomerIssues(all bool) ([]*customer.Issue, error)
	MustCustomerIssues(all bool) []*customer.Issue
	CustomerIssuesBasic() error
	CreateCustomerIssue(
		desk int,
		requestType int,
		summary string,
		description string,
	) (*models.CustomerRequestScheme, error)
	MustCreateCustomerIssue(
		desk int,
		requestType int,
		summary string,
		description string,
	) *models.CustomerRequestScheme
	Desks() (*models.ServiceDeskPageScheme, error)
	MustDesks() *models.ServiceDeskPageScheme
	RequestTypes(
		desk int,
		group int,
	) (*models.ProjectRequestTypePageScheme, error)
	MustRequestTypes(
		desk int,
		group int,
	) *models.ProjectRequestTypePageScheme
}
