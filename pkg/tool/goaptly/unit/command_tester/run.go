package command_tester

import (
	"github.com/funtimecoding/soil/pkg/system/linux/debian/aptly/mock_client"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/terminal/terminal_tester"
	"github.com/funtimecoding/soil/pkg/tool/goaptly"
	"github.com/spf13/cobra"
)

func (o *Tester) Run(
	c *mock_client.Client,
	arguments ...string,
) (string, string, int) {
	o.t.Helper()

	return terminal_tester.NewRunner(o.t).Run(
		func(m *terminal.Terminal) *cobra.Command {
			return goaptly.New(c, m)
		},
		arguments...,
	)
}
