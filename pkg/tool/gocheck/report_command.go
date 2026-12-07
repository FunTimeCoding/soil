package gocheck

import (
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	"github.com/funtimecoding/soil/pkg/tool/gofix"
	gofixConstant "github.com/funtimecoding/soil/pkg/tool/gofix/constant"
	"github.com/spf13/cobra"
)

func reportCommand(
	t *terminal.Terminal,
	v *option.Invocation,
) *cobra.Command {
	return &cobra.Command{
		Use:   join.Space(constant.ReportCommand, "[path...]"),
		Short: "Report the identifier segments the vocabulary lacks, with examples",
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			root, paths := repository(t, v, arguments)
			patterns := packagePatterns(root, paths)

			if len(patterns) == 0 {
				return
			}

			build_tag.Memoize()
			lint.Header(
				gofixConstant.Identity.Name(),
				root,
				lint.PatternDetail(patterns),
			)
			exitOnFailure(t, gofix.RunReport(root, patterns))
		},
	}
}
