package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/custom_field"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func (c *Client) CreateSelectionField(
	x context.Context,
	name string,
	label string,
	choiceSet string,
	objectTypes []string,
) (*custom_field.Field, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if _, e := c.ChoiceSet(x, choiceSet); e != nil {
		return nil, e
	}

	kind := netbox.BulkCustomFieldRequestType(constant.MultipleSelection)
	v := netbox.NewCustomFieldWithDefaults()
	v.Id = c.nextIdentifier()
	v.Name = name
	v.SetLabel(label)
	v.Type.Value = &kind
	v.ObjectTypes = objectTypes
	result := custom_field.New(v)
	result.ChoiceSet = choiceSet
	c.fields = append(c.fields, result)
	c.record("CreateSelectionField", name, choiceSet)

	return result, nil
}
