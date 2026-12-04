package gosalt

import (
	"github.com/funtimecoding/soil/pkg/errors"
	saltConstant "github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/compare_report"
	"github.com/funtimecoding/soil/pkg/salt/types/snapshot_origin"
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
	var snapshots []string
	result := &cobra.Command{
		Use:   "compare",
		Short: "Compare a state tree before and after a change",
		Long:  constant.CompareDescription,
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			facts := loadedFacts(work, snapshots)
			first := citedTree(work, before, pillar, environments)
			first.Target(facts)
			earlier := first.Analyze()

			if analysisRefusal(t, saltConstant.TreeBefore, earlier.Blocking) {
				return
			}

			second := citedTree(work, directories, pillar, environments)
			second.Target(facts)
			later := second.Analyze()

			if analysisRefusal(t, saltConstant.TreeAfter, later.Blocking) {
				return
			}

			var origins []*snapshot_origin.Origin

			for _, f := range facts {
				origins = append(origins, snapshot_origin.New(f))
			}

			t.EmitValue(compare_report.New(earlier, later, origins), nil)
		},
	}
	treeFlags(result, &directories, &environments)
	pillarFlag(result, &pillar)
	factsFlag(result, &snapshots)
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
