package gosalt

import (
	"github.com/funtimecoding/soil/pkg/salt/types/orphan_report"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosalt/constant"
	"github.com/spf13/cobra"
)

func orphans(
	work string,
	t *terminal.Terminal,
) *cobra.Command {
	var directories []string
	var environments []string
	var pillar []string
	var snapshots []string
	result := &cobra.Command{
		Use:   "orphans",
		Short: "Report unreached states and files",
		Long:  constant.OrphansDescription,
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			s := citedTree(work, directories, pillar, environments)
			s.Target(loadedFacts(work, snapshots))
			a := s.Analyze()

			if analysisRefusal(t, "", a.Blocking) {
				return
			}

			t.EmitValue(orphan_report.New(a), nil)
		},
	}
	treeFlags(result, &directories, &environments)
	pillarFlag(result, &pillar)
	factsFlag(result, &snapshots)

	return result
}
