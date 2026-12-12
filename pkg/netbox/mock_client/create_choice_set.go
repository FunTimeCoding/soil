package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func (c *Client) CreateChoiceSet(
	_ context.Context,
	name string,
	choices []string,
) (*choice_set.Set, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	v := netbox.NewCustomFieldChoiceSetWithDefaults()
	v.Id = c.nextIdentifier()
	v.Name = name
	result := choice_set.New(v)
	result.Choices = choices
	c.sets = append(c.sets, result)
	c.record("CreateChoiceSet", name)

	return result, nil
}
