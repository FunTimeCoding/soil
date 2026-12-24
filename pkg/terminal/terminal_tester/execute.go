package terminal_tester

import (
	"bytes"
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/terminal/command_end_recorder"
	"github.com/spf13/cobra"
)

func (r *Runner) execute(
	x context.Context,
	build func(*terminal.Terminal) *cobra.Command,
	arguments ...string,
) (string, string, int) {
	r.t.Helper()
	var output bytes.Buffer
	var failure bytes.Buffer
	code := 0
	o := build(
		terminal.New(
			command_end_recorder.New(),
			terminal.WithStreams(
				&output,
				&failure,
				func(c int) { panic(exitSignal(c)) },
			),
		),
	)
	o.SetArgs(arguments)
	func() {
		defer func() {
			if r := recover(); r != nil {
				c, okay := r.(exitSignal)

				if !okay {
					panic(r)
				}

				code = int(c)
			}
		}()
		assert.NoError(r.t, o.ExecuteContext(x))
	}()

	return output.String(), failure.String(), code
}
