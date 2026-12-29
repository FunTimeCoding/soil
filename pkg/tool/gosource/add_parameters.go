package gosource

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosource/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/face"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
	"github.com/spf13/cobra"
)

func addParameters(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var module string
	var f client.AdditionFunction
	var receiver string
	var alternatives []string
	var imports []string
	var dryRun bool
	var propagate bool
	var scope []string
	result := &cobra.Command{
		Use:   "add-parameters",
		Short: "Add a parameter to a function, or an interface method's family, and pass an argument at every call site",
		Args:  cobra.NoArgs,
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			if receiver != "" {
				f.Receiver = &receiver
			}

			if len(alternatives) > 0 {
				f.Alternatives = &alternatives
			}

			r, e := c.PostParameterAddition(
				o.Context(),
				client.AdditionRequest{
					Module:    module,
					Functions: []client.AdditionFunction{f},
					Imports:   &imports,
					Propagate: &propagate,
					Scope:     &scope,
					DryRun:    &dryRun,
				},
			)

			if e != nil {
				t.EmitDone(e)

				return
			}

			for _, l := range AdditionLines(r) {
				t.Line(l)
			}
		},
	}
	g := result.Flags()
	g.StringVar(
		&module,
		constant.ModuleFlag,
		"",
		"module name from the gosourced inventory (required)",
	)
	g.StringVar(
		&f.PackagePath,
		constant.PackageFlag,
		"",
		"import path of the function's package (required)",
	)
	g.StringVar(
		&f.Name,
		constant.NameFlag,
		"",
		"function or method name (required)",
	)
	g.StringVar(
		&receiver,
		constant.ReceiverFlag,
		"",
		"receiver type for a method; the interface, for its family",
	)
	g.StringVar(
		&f.Parameter,
		constant.ParameterFlag,
		"",
		"name of the new parameter (required)",
	)
	g.StringVar(
		&f.Type,
		constant.TypeFlag,
		"",
		"Go type of the new parameter (required)",
	)
	g.IntVar(
		&f.Position,
		constant.PositionFlag,
		0,
		"zero-based position among the parameters",
	)
	g.StringVar(
		&f.Argument,
		constant.ArgumentFlag,
		"",
		"expression passed at every call site (required)",
	)
	g.StringArrayVar(
		&alternatives,
		constant.AlternativeFlag,
		nil,
		"expression tried where the argument does not fit, in order; repeatable",
	)
	g.StringArrayVar(
		&imports,
		constant.ImportFlag,
		nil,
		"package path the type or arguments may name; repeatable",
	)
	g.BoolVar(
		&propagate,
		constant.PropagateFlag,
		false,
		"add the parameter to every caller where no argument fits, and to its callers, until one fits",
	)
	g.StringArrayVar(
		&scope,
		constant.ScopeFlag,
		nil,
		"import path propagate may change, a subtree with /...; repeatable, every package when absent",
	)
	g.BoolVar(
		&dryRun,
		constant.DryRunFlag,
		false,
		"report what would change without writing",
	)

	for _, name := range []string{
		constant.ModuleFlag,
		constant.PackageFlag,
		constant.NameFlag,
		constant.ParameterFlag,
		constant.TypeFlag,
		constant.ArgumentFlag,
	} {
		errors.Panic(result.MarkFlagRequired(name))
	}

	return result
}
