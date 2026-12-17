package guard

import (
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/command_context"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard/grant"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard/response"
	"github.com/spf13/cobra"
	"runtime"
)

func New(c *command_context.Context) *cobra.Command {
	result := &cobra.Command{
		Use:   "guard",
		Short: "Check a tool call for command mistakes (PreToolUse hook)",
		Args:  cobra.NoArgs,
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			if environment.Exists(constant.NoGuardEnvironment) {
				return
			}

			i := readInput()

			if i.ToolName != "Bash" {
				return
			}

			g := grant.New(o.Context(), c.Client(), i.SessionIdentifier)
			t := c.Terminal()

			if b := GrantedBlockReason(
				runtime.GOOS,
				i.ToolInput.Command,
				g,
			); b != "" {
				t.Blockln(constant.GuardBlockExit, b)

				return
			}

			a := askReasons(AskReason(i.ToolInput.Command), g.Asks())
			h := Hint(i.ToolInput.Command)

			if a != "" || h != "" {
				t.Line(string(notation.Marshal(response.NewDecision(a, h))))
			}
		},
	}

	return result
}
