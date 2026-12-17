package kestra

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kestra/constant"
	"github.com/kestra-io/client-sdk/go-sdk/v2/kestra_api_client"
)

func (c *Client) Flows(x context.Context, namespace string) []kestra_api_client.Flow {
	result, r, e := c.client.FlowsAPI.ListFlowsByNamespace(
		x,
		namespace,
		constant.MainTenant,
	).Execute()
	errors.PanicOnWebError(r, e)

	return result
}
