package terminal_tester

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/spf13/cobra"
)

func (r *Runner) Run(
	build func(*terminal.Terminal) *cobra.Command,
	arguments ...string,
) (string, string, int) {
	r.t.Helper()

	return r.execute(r.t.Context(), build, arguments...)
}
