package command_tester

import (
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/terminal/terminal_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosalt"
	"github.com/spf13/cobra"
)

func (s *Tester) Run(arguments ...string) (string, string, int) {
	s.t.Helper()

	return terminal_tester.NewRunner(s.t).Run(
		func(m *terminal.Terminal) *cobra.Command {
			return gosalt.New(system.WorkDirectory(), m)
		},
		arguments...,
	)
}
