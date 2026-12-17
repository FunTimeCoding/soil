package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/provision/ansible"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			c := ansible.NewEnvironment()
			c.Execute(x, c.Playbook("site.yml"))
		},
	)
}
