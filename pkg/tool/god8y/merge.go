package god8y

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/text/dictionary"
	"github.com/spf13/cobra"
)

func merge(
	directory string,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   "merge [file...]",
		Short: "Merge word lists into the dictionary",
		Args:  cobra.MinimumNArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			target := dictionaryPath(directory, t)
			added := dictionary.Merge(target, arguments...)
			console.Format("Merged %d new words into %s\n", added, target)
		},
	}

	return result
}
