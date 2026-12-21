package ladybird

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/run"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net"
	"strconv"
)

func (c *Client) launch(x context.Context) {
	port, l := system.ClaimPort()
	errors.PanicClose(l)
	c.address = net.JoinHostPort(webConstant.Loopback, strconv.Itoa(port))
	r := run.New()
	r.ProcessGroup()
	c.driver = r.Open(context.WithoutCancel(x), c.arguments(port)...)
}
