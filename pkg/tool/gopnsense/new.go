package gopnsense

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gopnsense/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/face"
	"github.com/spf13/cobra"
)

func New(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(
		queryCommand("leases", "List DHCP leases", c.ListLeases, t),
	)
	result.AddCommand(
		queryCommand("hosts", "List host entries", c.ListHosts, t),
	)
	result.AddCommand(queryCommand("pools", "List DHCP pools", c.ListPools, t))
	result.AddCommand(
		queryCommand("rules", "List firewall rules", c.ListRules, t),
	)
	result.AddCommand(
		queryCommand("aliases", "List firewall aliases", c.ListAliases, t),
	)
	result.AddCommand(
		queryCommand("source-nat", "List source NAT rules", c.ListSourceNat, t),
	)
	result.AddCommand(
		queryCommand(
			"forwards",
			"List Unbound query forwards",
			c.ListForwards,
			t,
		),
	)
	result.AddCommand(
		queryCommand(
			"blocklists",
			"List Unbound blocklists",
			c.ListBlocklists,
			t,
		),
	)
	result.AddCommand(interfaces(c, t))
	result.AddCommand(log(c, t))
	result.AddCommand(
		queryCommand("states", "Query the state table", c.FirewallStates, t),
	)
	result.AddCommand(addHost(c, t))
	result.AddCommand(setHost(c, t))
	result.AddCommand(deleteHost(c, t))
	result.AddCommand(reconfigure(c, t))

	return result
}
