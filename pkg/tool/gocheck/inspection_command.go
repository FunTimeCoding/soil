package gocheck

import (
	"fmt"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/lint/inspection_export"
	inspectionOption "github.com/funtimecoding/soil/pkg/lint/inspection_export/option"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	"github.com/spf13/cobra"
)

func inspectionCommand(
	t *terminal.Terminal,
	v *option.Invocation,
) *cobra.Command {
	var list string
	var asNotation bool
	result := &cobra.Command{
		Use: join.Space(
			constant.InspectionCommand,
			"<export directory> [path...]",
		),
		Short: "Tally a GoLand inspection export per inspection: open, declined, in generated files, or gone",
		Args:  cobra.MinimumNArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			root, paths := repository(t, v, arguments[1:])
			o := inspectionOption.New(root, arguments[0])
			o.Paths = paths
			findings, e := inspection_export.Read(o)

			if e != nil {
				t.Exitln(e)

				return
			}

			if list != "" {
				findings = inspectionOnly(findings, list)
			}

			if asNotation {
				t.Line(string(notation.Marshal(findings)))

				return
			}

			if list != "" {
				for _, f := range findings {
					t.Line(
						fmt.Sprintf(
							constant.InspectionFinding,
							f.Category,
							f.Path,
							f.Line,
							f.Description,
						),
					)
				}

				return
			}

			printTally(t, findings)
		},
	}
	result.Flags().StringVar(
		&list,
		constant.ListFlag,
		"",
		"List one inspection's findings, such as GoUnusedParameter",
	)
	result.Flags().BoolVar(
		&asNotation,
		argumentConstant.Notation,
		false,
		"Print the findings as JSON",
	)

	return result
}
