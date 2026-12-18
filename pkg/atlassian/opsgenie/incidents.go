package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/incident"
)

func (c *Client) Incidents(x context.Context, query string) []incident.Incident {
	r, e := c.userClient.Incident.List(x, &incident.ListRequest{Query: query})
	errors.PanicOnError(e)

	return r.Incidents
}
