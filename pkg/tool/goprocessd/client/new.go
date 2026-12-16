package client

import (
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func New(
	l *locator.Locator,
	a face.Authorizer,
	o ...stall_client.Option,
) *Client {
	return build(l, a, stall_client.New().Traced().Apply(o...).Build())
}
