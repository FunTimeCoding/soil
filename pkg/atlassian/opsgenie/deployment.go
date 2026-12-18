package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/deployment"
)

func (c *Client) Deployment(x context.Context, identifier string) *deployment.GetDeploymentResult {
	result, e := c.userClient.Deployment.Get(
		x,
		&deployment.GetDeploymentRequest{
			IdentifierType:  deployment.DEPLOYMENT_ID,
			IdentifierValue: identifier,
		},
	)
	errors.PanicOnError(e)

	return result
}
