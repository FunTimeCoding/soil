package opnsense

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/constant"
	"github.com/funtimecoding/soil/pkg/opnsense/request"
)

func (c *Client) AddHost(
	x context.Context,
	h *request.Host,
) (string, error) {
	result, e := postSave(
		x,
		c,
		constant.HostSubject,
		constant.HostAdd,
		request.NewHostWrapper(h),
		nil,
	)

	if e != nil {
		return "", e
	}

	return result.Identifier, nil
}
