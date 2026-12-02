package gosalt

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/salt/types/compare_report"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosalt/constant"
	"github.com/spf13/cobra"
)

func compare(
	work string,
	t *terminal.Terminal,
) *cobra.Command {
	var directories []string
	var before []string
	var environments []string
	var pillar []string
	result := &cobra.Command{
		Use:   "compare",
		Short: "Compare a state tree before and after a change",
		Long:  constant.CompareDescription,
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			t.EmitValue(
				compare_report.New(
					citedTree(work, before, pillar, environments).Analyze(),
					citedTree(work, directories, pillar, environments).Analyze(),
				),
				nil,
			)
		},
	}
	treeFlags(result, &directories, &environments)
	pillarFlag(result, &pillar)
	f := result.Flags()
	f.StringSliceVar(
		&before,
		constant.BeforeArgument,
		nil,
		constant.BeforeUsage,
	)
	errors.PanicOnError(result.MarkFlagRequired(constant.BeforeArgument))

	return result
}
