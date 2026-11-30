package goname

import (
	"github.com/funtimecoding/soil/pkg/hetzner"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goname/constant"
	"github.com/spf13/cobra"
)

func New(
	c *hetzner.Client,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(listZones(c))
	result.AddCommand(listRecords(c, t))
	result.AddCommand(addRecord(c, t))
	result.AddCommand(deleteRecord(c, t))

	return result
}
