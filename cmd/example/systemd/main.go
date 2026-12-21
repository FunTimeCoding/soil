package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/ssh"
	"github.com/funtimecoding/soil/pkg/ssh/command"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd"
	"github.com/funtimecoding/soil/pkg/system/secure_shell"
	"github.com/funtimecoding/soil/pkg/time"
)

func main() {
	a := argument.NewSimple("systemd-example")
	a.ParseSimple()
	host := a.RequiredPositional(0, "HOST")
	service := a.RequiredPositional(1, "SERVICE")
	console.Format("Host: %s\n", host)
	console.Format("Service: %s\n", service)
	interrupt.Run(
		func(x context.Context) {
			s := ssh.New(system.User().Username, host, true).WithKnownHosts(
				secure_shell.KnownHostsPath(system.Home()),
			).MustDial(x)
			defer s.Close()
			c := systemd.New(s)

			if false {
				console.Format("List: %+v\n", c.ListOutput())
				console.Format("Not found: %+v\n", c.NotFoundOutput())
				console.Format("Status: %+v\n", c.Status(service))
			}

			if false {
				console.Format(
					"Is active running: %v\n",
					c.IsActiveRunning(service),
				)
				console.Format(
					"Start time: %v\n",
					time.Format(c.StartTime(service)),
				)
			}

			if true {
				s.RunCommand(command.New("sudo echo $TEST").Set("TEST", "yay")).Print()
			}
		},
	)
}
