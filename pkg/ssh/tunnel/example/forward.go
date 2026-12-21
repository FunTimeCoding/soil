package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/ssh"
	"github.com/funtimecoding/soil/pkg/ssh/constant"
	"github.com/funtimecoding/soil/pkg/ssh/tunnel"
	"github.com/funtimecoding/soil/pkg/system"
	"net"
	"strconv"
)

func Forward(x context.Context) {
	a := argument.NewSimple("tunnel")
	a.String(argumentConstant.User, "", "Relay user")
	a.String(argumentConstant.Host, "", "Relay host")
	a.String(constant.TargetHost, "", "Target host")
	a.Integer(constant.TargetPort, 0, "Target port")
	a.ParseSimple()
	c := ssh.New(
		a.Required(argumentConstant.User),
		a.Required(argumentConstant.Host),
		false,
	).MustDial(x)
	defer c.Close()
	t := tunnel.New(
		c,
		net.JoinHostPort(
			a.Required(constant.TargetHost),
			strconv.Itoa(a.RequiredInteger(constant.TargetPort)),
		),
	)
	defer t.Close()
	port, e := t.Start(x)
	errors.Panic(e)
	console.Format("Forward up on port %d\n", port)
	console.Line("Sleep 10")
	system.Sleep(10)
	console.Line("Stop")
}
