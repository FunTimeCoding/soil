package protocol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/face"
)

func New(
	x context.Context,
	c face.ChromiumClient,
	tab string,
) *Protocol {
	t := c.MustHostTab(x, tab)

	if t == nil {
		panic(constant.ChromiumTabNotFound)
	}

	return &Protocol{client: c, identifier: t.Identifier}
}
