package check_tester

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/terminal/terminal_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocheck"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	"github.com/spf13/cobra"
)

func (o *Tester) Command(
	home string,
	arguments ...string,
) (string, string, int) {
	o.t.Helper()
	var failure string
	var code int
	printed := testutil.CaptureStdout(
		func() {
			_, failure, code = terminal_tester.NewRunner(o.t).Run(
				func(x *terminal.Terminal) *cobra.Command {
					return gocheck.New(
						x,
						option.NewInvocation(home, home, "", nil),
					)
				},
				arguments...,
			)
		},
	)

	return printed, failure, code
}
