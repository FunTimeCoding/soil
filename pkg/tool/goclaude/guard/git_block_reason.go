package guard

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard/git_call"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard/grant"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard/shell_script"
	goclaudedConstant "github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func gitBlockReason(
	s *shell_script.Script,
	g *grant.Grant,
) string {
	readable := g != nil && !s.Unparsed()

	for _, c := range git_call.Calls(s) {
		b := c.BlockReason()

		if b == "" {
			continue
		}

		if !readable || !c.Grantable() {
			return b
		}

		if g.Holds() {
			g.Ask(
				fmt.Sprintf(
					constant.GitGrantedAsk,
					c.Subcommand(),
					goclaudedConstant.GitWriteToggle,
				),
			)

			continue
		}

		if f := g.Failure(); f != nil {
			return fmt.Sprintf(
				constant.GitGrantUnreadReason,
				c.Subcommand(),
				goclaudedConstant.AllowLabel,
				f,
			)
		}

		return b
	}

	return ""
}
