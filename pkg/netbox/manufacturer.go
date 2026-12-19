package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/manufacturer"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Manufacturer(
	x context.Context,
	n string,
) (*manufacturer.Manufacturer, error) {
	listed, _, e := c.client.DcimAPI.DcimManufacturersList(x).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		manufacturer.NewSlice(listed.Results),
		n,
		func(v *manufacturer.Manufacturer) string { return v.Name },
		constant.ManufacturerKind,
	)
}
