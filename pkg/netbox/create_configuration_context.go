package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_assignment"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CreateConfigurationContext(
	x context.Context,
	name string,
	weight int32,
	payload map[string]any,
	a *configuration_assignment.Assignment,
) (*configuration_context.Context, error) {
	q := netbox.NewConfigContextRequest(payload, name)
	q.SetWeight(weight)

	if e := c.assignmentFields(x, q, a); e != nil {
		return nil, e
	}

	result, _, f := c.client.ExtrasAPI.ExtrasConfigContextsCreate(
		x,
	).ConfigContextRequest(*q).Execute()

	if f != nil {
		return nil, refusal.Classify(f)
	}

	return configuration_context.New(result), nil
}
