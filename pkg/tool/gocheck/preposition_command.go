package gocheck

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/preposition_name/report"
	reportOption "github.com/funtimecoding/soil/pkg/lint/analyzer/preposition_name/report/option"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	"github.com/spf13/cobra"
)

func prepositionCommand(
	t *terminal.Terminal,
	v *option.Invocation,
) *cobra.Command {
	o := reportOption.New()
	result := &cobra.Command{
		Use:   join.Space(constant.PrepositionCommand, "[path...]"),
		Short: "Count the names preposition_name flags by word, kind and scope, or list them with --list",
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			o.Root, o.Paths = repository(t, v, arguments)
			exitOnFailure(t, report.Run(o))
		},
	}
	result.Flags().BoolVar(
		&o.Notation,
		argumentConstant.Notation,
		false,
		"Print the names as JSON",
	)
	result.Flags().BoolVar(
		&o.List,
		constant.ListFlag,
		false,
		"List every name with its kind, scope, references and detail",
	)
	result.Flags().StringVar(
		&o.Kind,
		constant.KindFlag,
		"",
		"Only names of this kind: function, method, interface_method, type, field, constant, variable, parameter, result, receiver, local, import, label",
	)
	result.Flags().StringVar(
		&o.Word,
		constant.WordFlag,
		"",
		"Only names carrying this preposition",
	)
	result.Flags().StringVar(
		&o.Scope,
		constant.ScopeFlag,
		"",
		"Only names in this scope: production, test, support, mock, example",
	)

	return result
}
