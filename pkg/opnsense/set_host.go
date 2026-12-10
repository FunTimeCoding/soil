package opnsense

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/opnsense/constant"
	"github.com/funtimecoding/soil/pkg/opnsense/request"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (c *Client) SetHost(
	x context.Context,
	identifier string,
	h *request.Host,
) error {
	_, e := postSave(
		x,
		c,
		constant.HostSubject,
		join.Slash([]string{constant.HostSet, identifier}),
		request.NewHostWrapper(h),
		not_found.New(constant.HostSubject, identifier),
	)

	return e
}
