package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/custom_field"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CustomField(
	x context.Context,
	n string,
) (*custom_field.Field, error) {
	listed, _, e := c.client.ExtrasAPI.ExtrasCustomFieldsList(x).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		custom_field.NewSlice(listed.Results),
		n,
		func(v *custom_field.Field) string { return v.Name },
		constant.CustomFieldKind,
	)
}
