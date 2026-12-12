package netbox

import (
	"context"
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
	s, e := c.ChoiceSet(x, choiceSet)

	if e != nil {
		return nil, e
	}

	q := netbox.NewWritableCustomFieldRequest(name, objectTypes)
	q.SetType(netbox.PATCHEDWRITABLECUSTOMFIELDREQUESTTYPE_MULTISELECT)
	q.SetChoiceSet(s.Identifier)

	if label != "" {
		q.SetLabel(label)
	}

	return c.createField(x, q)
}
