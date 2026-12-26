package gomcp

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/spf13/cobra"
)

func authenticateCommand(
	t *terminal.Terminal,
	o *option,
) *cobra.Command {
	return &cobra.Command{
		Use:   "authenticate [server...]",
		Short: "Say for each server whether it accepts its credential: authenticated, rejected, unreachable or failed; no server means every http server in .mcp.json",
		Run: func(
			c *cobra.Command,
			arguments []string,
		) {
			servers := arguments

			if len(servers) == 0 {
				all, e := remoteServers(o.directory)

				if e != nil {
					t.Exitln(e)

					return
				}

				servers = all
			}

			accepted := true

			for _, v := range servers {
				_, done, e := open(c.Context(), o, v)

				if e == nil {
					done()
				} else {
					accepted = false
				}

				t.Line(outcome(v, e))
			}

			if !accepted {
				t.Exit(1)
			}
		},
	}
}
