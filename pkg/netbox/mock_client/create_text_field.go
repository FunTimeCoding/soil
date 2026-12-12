package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/custom_field"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func (c *Client) CreateTextField(
	_ context.Context,
	name string,
	label string,
	objectTypes []string,
) (*custom_field.Field, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	kind := netbox.BulkCustomFieldRequestType(constant.TextField)
	v := netbox.NewCustomFieldWithDefaults()
	v.Id = c.nextIdentifier()
	v.Name = name
	v.SetLabel(label)
	v.Type.Value = &kind
	v.ObjectTypes = objectTypes
	result := custom_field.New(v)
	c.fields = append(c.fields, result)
	c.record("CreateTextField", name)

	return result, nil
}
