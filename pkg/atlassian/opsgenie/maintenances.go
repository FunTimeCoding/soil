package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/maintenance"
)

func (c *Client) Maintenances(x context.Context) []maintenance.Maintenance {
	r, e := c.userClient.Maintenance.List(
		x,
		&maintenance.ListRequest{Type: maintenance.All},
	)
	errors.PanicOnError(e)

	return r.Maintenances
}
