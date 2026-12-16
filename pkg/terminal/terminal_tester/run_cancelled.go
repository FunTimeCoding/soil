package terminal_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/spf13/cobra"
)

func (r *Runner) RunCancelled(
	build func(*terminal.Terminal) *cobra.Command,
	arguments ...string,
) (string, string, int) {
	r.t.Helper()
	x, cancel := context.WithCancel(r.t.Context())
	cancel()

	return r.execute(x, build, arguments...)
}
