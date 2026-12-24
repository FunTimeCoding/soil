package gomcp_tester

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/terminal/terminal_tester"
	"github.com/funtimecoding/soil/pkg/tool/gomcp"
	"github.com/spf13/cobra"
)

func (o *Tester) Run(arguments ...string) (string, string, int) {
	o.t.Helper()

	return terminal_tester.NewRunner(o.t).Run(
		func(m *terminal.Terminal) *cobra.Command { return gomcp.New(m) },
		arguments...,
	)
}
