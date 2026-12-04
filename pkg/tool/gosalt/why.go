package gosalt

import (
	"github.com/funtimecoding/soil/pkg/salt/state_tree"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosalt/constant"
	"github.com/spf13/cobra"
)

func why(
	work string,
	t *terminal.Terminal,
) *cobra.Command {
	var directories []string
	var environments []string
	var snapshots []string
	result := &cobra.Command{
		Use:   "why [state]",
		Short: "Show how top.sls reaches a state",
		Long:  constant.WhyDescription,
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			s := state_tree.New(resolved(work, directories), environments)
			s.Target(loadedFacts(work, snapshots))

			if analysisRefusal(t, "", s.Blocking()) {
				return
			}

			t.EmitValue(s.Why(arguments[0]))
		},
	}
	treeFlags(result, &directories, &environments)
	factsFlag(result, &snapshots)

	return result
}
