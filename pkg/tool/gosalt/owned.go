package gosalt

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosalt/constant"
	"github.com/spf13/cobra"
)

func owned(
	work string,
	t *terminal.Terminal,
) *cobra.Command {
	var directories []string
	var environments []string
	var pillar []string
	result := &cobra.Command{
		Use:   "owned [state]...",
		Short: "List the files that go with a set of states",
		Long:  constant.OwnedDescription,
		Args:  cobra.MinimumNArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			s := citedTree(work, directories, pillar, environments)

			if analysisRefusal(t, "", s.Blocking()) {
				return
			}

			t.EmitValue(s.Owned(arguments), nil)
		},
	}
	treeFlags(result, &directories, &environments)
	pillarFlag(result, &pillar)

	return result
}
