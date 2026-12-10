package opnsense

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (c *Client) DeleteHost(
	x context.Context,
	identifier string,
) error {
	return postDelete(
		x,
		c,
		constant.HostSubject,
		join.Slash([]string{constant.HostDelete, identifier}),
		identifier,
	)
}
