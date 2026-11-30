package gotechnitium

import (
	"github.com/funtimecoding/soil/pkg/technitium"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gotechnitium/constant"
	"github.com/spf13/cobra"
)

func New(
	c *technitium.Client,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(listZones(c))
	result.AddCommand(createZone(c))
	result.AddCommand(listRecords(c))
	result.AddCommand(addRecord(c))
	result.AddCommand(deleteRecord(c))
	result.AddCommand(listKeys(c))
	result.AddCommand(addKey(c, t))
	result.AddCommand(zoneOptions(c))
	result.AddCommand(allowUpdate(c, t))
	result.AddCommand(allowTransfer(c, t))

	return result
}
