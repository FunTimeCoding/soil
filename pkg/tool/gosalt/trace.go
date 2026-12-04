package gosalt

import (
	"github.com/funtimecoding/soil/pkg/salt/state_tree"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosalt/constant"
	"github.com/spf13/cobra"
)

func trace(
	work string,
	t *terminal.Terminal,
) *cobra.Command {
	var directories []string
	var environments []string
	result := &cobra.Command{
		Use:   "trace [target]",
		Short: "Show what a top.sls target brings in",
		Long:  constant.TraceDescription,
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			s := state_tree.New(resolved(work, directories), environments)

			if analysisRefusal(t, "", s.Blocking()) {
				return
			}

			t.EmitValue(s.Trace(arguments[0]))
		},
	}
	treeFlags(result, &directories, &environments)

	return result
}
