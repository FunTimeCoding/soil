package gocheck

import (
	"fmt"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/lint/unreached_function"
	unreachedOption "github.com/funtimecoding/soil/pkg/lint/unreached_function/option"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	"github.com/spf13/cobra"
)

func unreachedCommand(
	t *terminal.Terminal,
	v *option.Invocation,
) *cobra.Command {
	var callers []string
	var asNotation bool
	result := &cobra.Command{
		Use:   join.Space(constant.UnreachedCommand, "[path...]"),
		Short: "List the functions no main or test reaches, per file, whole files first",
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			root, paths := repository(t, v, arguments)
			o := unreachedOption.New(root)
			o.Paths = paths
			o.Callers = callers
			files, e := unreached_function.Run(o)

			if e != nil {
				t.Exitln(e)

				return
			}

			if asNotation {
				t.Line(string(notation.Marshal(files)))

				return
			}

			whole, functions, kept := 0, 0, 0

			for _, f := range files {
				if f.Whole {
					whole++
					t.Line(fmt.Sprintf(constant.UnreachedWhole, f.Path))
				}
			}

			for _, f := range files {
				functions += len(f.Unreached)
				kept += len(f.Kept)

				if !f.Whole && len(f.Unreached) > 0 {
					t.Line(
						fmt.Sprintf(
							constant.UnreachedPartly,
							f.Path,
							join.CommaSpace(f.Unreached),
						),
					)
				}

				if len(f.Kept) > 0 {
					t.Line(
						fmt.Sprintf(
							constant.UnreachedKept,
							f.Path,
							join.CommaSpace(f.Kept),
						),
					)
				}
			}

			t.Line(
				fmt.Sprintf(
					constant.UnreachedTotal,
					len(files),
					whole,
					functions,
					kept,
				),
			)
		},
	}
	result.Flags().StringSliceVar(
		&callers,
		constant.CallerFlag,
		nil,
		"modules whose mains and tests also count as callers, such as a downstream repository",
	)
	result.Flags().BoolVar(
		&asNotation,
		argumentConstant.Notation,
		false,
		"Print the files as JSON",
	)

	return result
}
