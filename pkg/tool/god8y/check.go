package god8y

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/text/dictionary/check/duplicate"
	"github.com/funtimecoding/soil/pkg/text/dictionary/check/missing"
	"github.com/funtimecoding/soil/pkg/text/dictionary/check/order"
	"github.com/spf13/cobra"
)

func check(
	directory string,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   "check",
		Short: "Sort the dictionary, then report unused and duplicate words",
		Args:  cobra.NoArgs,
		Run: func(
			*cobra.Command,
			[]string,
		) {
			path := dictionaryPath(directory, t)
			order.Run(path)
			missing.Run(path, directory)
			duplicate.Run(path)
		},
	}

	return result
}
