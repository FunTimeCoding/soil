package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/custom_field"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func (c *Client) CreateTextField(
	x context.Context,
	name string,
	label string,
	objectTypes []string,
) (*custom_field.Field, error) {
	q := netbox.NewWritableCustomFieldRequest(name, objectTypes)
	q.SetType(netbox.PATCHEDWRITABLECUSTOMFIELDREQUESTTYPE_TEXT)

	if label != "" {
		q.SetLabel(label)
	}

	return c.createField(x, q)
}
