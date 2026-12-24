package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/ssh"
	"github.com/funtimecoding/soil/pkg/ssh/example"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/join"
)

func main() {
	a := argument.NewSimple("ssh-example")
	a.ParseSimple()
	n := a.RequiredPositional(0, "NODE")
	console.Format("Node: %s\n", n)
	interrupt.Run(
		func(x context.Context) {
			if true {
				example.Agent(x, n)
			}

			if false {
				s := ssh.New(
					system.User().Username,
					n,
					false,
					ssh.WithKeyFile(
						join.Absolute(
							system.Home(),
							systemConstant.SecureShellConfigurationDirectory,
							"ansible",
						),
						"id_rsa_insecure",
					),
				).MustDial(x)
				defer s.Close()
				r := s.Run("ls")
				console.Format("Run: %s\n", r.OutputString)
			}
		},
	)
}
