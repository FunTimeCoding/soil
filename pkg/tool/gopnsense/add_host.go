package gopnsense

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/face"
	"github.com/spf13/cobra"
)

func addHost(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	f := &HostFlags{}
	result := &cobra.Command{
		Use:   "add-host",
		Short: "Add a Dnsmasq host entry",
		Run: func(
			command *cobra.Command,
			_ []string,
		) {
			t.EmitValue(c.AddHost(command.Context(), *hostRequest(f), f.apply))
		},
	}
	registerHostFlags(result, f)

	return result
}
