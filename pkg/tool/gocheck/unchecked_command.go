package gocheck

import (
	"github.com/funtimecoding/soil/pkg/lint"
	lintOption "github.com/funtimecoding/soil/pkg/lint/option"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	golintConstant "github.com/funtimecoding/soil/pkg/tool/golint/constant"
	"github.com/spf13/cobra"
)

func uncheckedCommand(
	t *terminal.Terminal,
	v *option.Invocation,
) *cobra.Command {
	return &cobra.Command{
		Use:   join.Space(constant.UncheckedCommand, "[path...]"),
		Short: "List the markdown references golint's pointer check left unchecked, by reason",
		Run: func(
			c *cobra.Command,
			arguments []string,
		) {
			root, paths := repository(t, v, arguments)
			l := lintOption.New("", false)
			l.Scopes = paths
			l.Unchecked = true

			if found := lint.Lint(
				c.Context(),
				golintConstant.Identity.Name(),
				root,
				l,
			); found {
				t.Exit(1)
			}
		},
	}
}
