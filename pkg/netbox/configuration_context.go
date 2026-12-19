package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ConfigurationContext(
	x context.Context,
	n string,
) (*configuration_context.Context, error) {
	listed, _, e := c.client.ExtrasAPI.ExtrasConfigContextsList(x).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		configuration_context.NewSlice(listed.Results),
		n,
		func(v *configuration_context.Context) string { return v.Name },
		constant.ConfigurationContextKind,
	)
}
