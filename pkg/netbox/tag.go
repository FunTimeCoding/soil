package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tag"
)

func (c *Client) Tag(
	x context.Context,
	n string,
) (*tag.Tag, error) {
	listed, _, e := c.client.ExtrasAPI.ExtrasTagsList(x).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		tag.NewSlice(listed.Results),
		n,
		func(v *tag.Tag) string { return v.Name },
		constant.TagKind,
	)
}
