package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
)

func (c *Client) ConfigurationContext(
	_ context.Context,
	n string,
) (*configuration_context.Context, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return name_match.Exact(
		c.contexts,
		n,
		func(v *configuration_context.Context) string { return v.Name },
		constant.ConfigurationContextKind,
	)
}
