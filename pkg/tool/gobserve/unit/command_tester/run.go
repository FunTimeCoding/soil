package command_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/check/loki/option"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/terminal/terminal_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserve"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/spf13/cobra"
)

func (o *Tester) Run(arguments ...string) (string, string, int) {
	o.t.Helper()
	c := gobserve.NewClients()
	c.Observe = func() face.Client { return o.Observe }

	return terminal_tester.Run(
		o.t,
		func(t *terminal.Terminal) *cobra.Command {
			return gobserve.New(c, option.New(), "", t)
		},
		arguments...,
	)
}
