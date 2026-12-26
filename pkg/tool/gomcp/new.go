package gomcp

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gomcp/constant"
	"github.com/spf13/cobra"
)

func New(t *terminal.Terminal) *cobra.Command {
	o := &option{}
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	f := result.PersistentFlags()
	f.StringVar(
		&o.directory,
		constant.DirectoryFlag,
		soil.CurrentDirectory,
		"the directory whose .mcp.json names the servers",
	)
	f.StringVar(
		&o.token,
		constant.TokenFlag,
		"",
		"bearer token, replacing any the server's entry carries",
	)
	result.AddCommand(listCommand(t, o))
	result.AddCommand(callCommand(t, o))
	result.AddCommand(authenticateCommand(t, o))

	return result
}
