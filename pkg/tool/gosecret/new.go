package gosecret

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosecret/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/face"
	"github.com/spf13/cobra"
)

func New(
	work string,
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(
		manifestCommand(
			work,
			t,
			constant.DecodeUsage,
			"Write a .decoded.txt beside every secret manifest",
			constant.Decode,
		),
	)
	result.AddCommand(
		manifestCommand(
			work,
			t,
			constant.CheckUsage,
			"Verify every .decoded.txt matches its secret manifest",
			constant.Check,
		),
	)
	result.AddCommand(
		manifestCommand(
			work,
			t,
			constant.EncodeUsage,
			"Write every .decoded.txt back into its secret manifest",
			constant.Encode,
		),
	)
	result.AddCommand(statusCommand(t, c))
	result.AddCommand(listCommand(t, c))
	result.AddCommand(showCommand(t, c))
	result.AddCommand(revealCommand(t, c))
	result.AddCommand(putCommand(t, c))
	result.AddCommand(removeCommand(t, c))
	result.AddCommand(deleteCommand(t, c))
	result.AddCommand(migrateCommand(t, c))

	return result
}
