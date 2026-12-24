package gocheck

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	"github.com/spf13/cobra"
)

func New(
	t *terminal.Terminal,
	v *option.Invocation,
) *cobra.Command {
	o := option.New()
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
		Args:  cobra.ArbitraryArgs,
		Run: func(
			c *cobra.Command,
			arguments []string,
		) {
			runRoot(c.Context(), t, v, o, arguments)
		},
	}
	result.PersistentFlags().StringVar(
		&v.Root,
		argumentConstant.Root,
		"",
		"Repository root to check, discovered upward from the working directory when empty",
	)
	f := result.Flags()
	f.BoolVar(
		&o.Fix,
		argumentConstant.Fix,
		false,
		"Apply what golint and gofix can fix instead of reporting it",
	)
	f.StringVar(
		&v.Reach,
		constant.Reach,
		"",
		"Check only what a session's changes reach: own for this session, or a session's name",
	)
	f.BoolVar(
		&o.Fresh,
		constant.Fresh,
		false,
		"Check every package again instead of skipping those cached as clean at an unchanged key",
	)
	f.BoolVar(
		&v.Local,
		argumentConstant.Local,
		false,
		"Run in this process with the lint code on disk instead of asking gosourced",
	)
	f.BoolVar(
		&o.Comment,
		constant.Comment,
		false,
		"Include the stray_comment lint (default on where strata/tool/goanalyze.yaml sets comment: true)",
	)
	f.BoolVar(
		&v.Summary,
		argumentConstant.Summary,
		false,
		"Print one line per modified file instead of per-edit detail",
	)
	result.AddCommand(uncheckedCommand(t, v))
	result.AddCommand(renameCommand(t, v))
	result.AddCommand(reportCommand(t, v))
	result.AddCommand(prepositionCommand(t, v))
	result.AddCommand(unreachedCommand(t, v))
	result.AddCommand(inspectionCommand(t, v))
	result.AddCommand(auditCommand(t, v))

	return result
}
