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
	var baseRoots []string
	var environments []string
	var pillar []string
	var snapshots []string
	result := &cobra.Command{
		Use:   "compare",
		Short: "Compare a state tree's base with its head",
		Long:  constant.CompareDescription,
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			facts := loadedFacts(work, snapshots)
			baseTree := citedTree(work, baseRoots, pillar, environments)
			baseTree.Target(facts)
			base := baseTree.Analyze()

			if analysisRefusal(t, saltConstant.TreeBase, base.Blocking) {
				return
			}

			headTree := citedTree(work, directories, pillar, environments)
			headTree.Target(facts)
			head := headTree.Analyze()

			if analysisRefusal(t, saltConstant.TreeHead, head.Blocking) {
				return
			}

			var origins []*snapshot_origin.Origin

			for _, f := range facts {
				origins = append(origins, snapshot_origin.New(f))
			}

			t.EmitValue(compare_report.New(base, head, origins), nil)
		},
	}
	treeFlags(result, &directories, &environments)
	pillarFlag(result, &pillar)
	factsFlag(result, &snapshots)
	f := result.Flags()
	f.StringSliceVar(&baseRoots, constant.BaseArgument, nil, constant.BaseUsage)
	errors.PanicOnError(result.MarkFlagRequired(constant.BaseArgument))

	return result
}
