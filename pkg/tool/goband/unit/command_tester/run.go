package command_tester

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/terminal/terminal_tester"
	"github.com/funtimecoding/soil/pkg/tool/goband"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/unit/base"
	"github.com/spf13/cobra"
	"testing"
)

func Run(
	t *testing.T,
	s *base.Server,
	arguments ...string,
) (string, string, int) {
	t.Helper()

	return terminal_tester.NewRunner(t).Run(
		func(m *terminal.Terminal) *cobra.Command {
			return goband.New(s.BandClient(), m)
		},
		arguments...,
	)
}
