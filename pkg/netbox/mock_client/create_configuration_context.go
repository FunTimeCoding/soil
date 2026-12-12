package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_assignment"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func (c *Client) CreateConfigurationContext(
	_ context.Context,
	name string,
	weight int32,
	payload map[string]any,
	a *configuration_assignment.Assignment,
) (*configuration_context.Context, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	v := netbox.NewConfigContextWithDefaults()
	v.Id = c.nextIdentifier()
	v.Name = name
	v.SetWeight(weight)
	v.SetIsActive(true)
	v.Data = payload
	result := configuration_context.New(v)
	assign(result, a)
	c.contexts = append(c.contexts, result)
	c.record("CreateConfigurationContext", name)

	return result, nil
}
