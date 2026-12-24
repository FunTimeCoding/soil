package gomcp

import (
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gomcp/constant"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

func callCommand(
	t *terminal.Terminal,
	o *option,
) *cobra.Command {
	var raw bool
	result := &cobra.Command{
		Use:   "call <server> <tool> ['<arguments as JSON>']",
		Short: "Call one tool and print its text, or its whole result with --raw",
		Args:  cobra.RangeArgs(2, 3),
		Run: func(
			c *cobra.Command,
			arguments []string,
		) {
			a, e := toolArguments(arguments[2:])

			if e != nil {
				t.Exitln(e)

				return
			}

			s, done, f := open(c.Context(), o, arguments[0])

			if f != nil {
				t.Exitln(f)

				return
			}

			defer done()
			r, g := s.CallTool(
				c.Context(),
				&mcp.CallToolParams{Name: arguments[1], Arguments: a},
			)

			if g != nil {
				t.Exitln(g)

				return
			}

			if raw {
				t.Line(string(notation.Marshal(r)))
			} else {
				for _, v := range r.Content {
					if text, okay := v.(*mcp.TextContent); okay {
						t.Line(text.Text)
					}
				}
			}

			if r.IsError {
				t.Exit(1)
			}
		},
	}
	result.Flags().BoolVar(
		&raw,
		constant.RawFlag,
		false,
		"print the whole result as JSON",
	)

	return result
}
