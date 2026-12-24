package gomcp

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gomcp/constant"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

func listCommand(
	t *terminal.Terminal,
	o *option,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list <server>",
		Short: "List a server's tools",
		Args:  cobra.ExactArgs(1),
		Run: func(
			c *cobra.Command,
			arguments []string,
		) {
			s, done, e := open(c.Context(), o, arguments[0])

			if e != nil {
				t.Exitln(e)

				return
			}

			defer done()
			r, f := s.ListTools(c.Context(), &mcp.ListToolsParams{})

			if f != nil {
				t.Exitln(f)

				return
			}

			for _, v := range r.Tools {
				t.Line(fmt.Sprintf(constant.ToolLine, v.Name, v.Description))
			}
		},
	}
}
