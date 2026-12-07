package gocheck

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	"github.com/funtimecoding/soil/pkg/tool/gofix"
	gofixConstant "github.com/funtimecoding/soil/pkg/tool/gofix/constant"
	"github.com/spf13/cobra"
)

func renameCommand(
	t *terminal.Terminal,
	v *option.Invocation,
) *cobra.Command {
	var fix bool
	result := &cobra.Command{
		Use:   join.Space(constant.RenameCommand, "[path...]"),
		Short: "Rename variables to their type's letters - a diff, or applied with --fix",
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
			r := output.NewResultsWithDirectory(root)
			gofix.RunVariableNamingFix(patterns, root, !fix, r)

			if found := output.PrintResults(r.Entries, false); found {
				t.Exit(1)
			}
		},
	}
	result.Flags().BoolVar(
		&fix,
		argumentConstant.Fix,
		false,
		"Apply the renames instead of showing them",
	)

	return result
}
