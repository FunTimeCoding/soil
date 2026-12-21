package client

import (
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/domain/control_socket"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func NewLocal(
	home string,
	procfilePath string,
) *Client {
	return build(
		locator.New(constant.Identity.Name()).Insecure(),
		nil,
		stall_client.New().Traced().Socket(
			control_socket.Path(home, procfilePath),
		).Build(),
	)
}
