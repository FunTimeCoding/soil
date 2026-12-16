package gonetbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/spf13/cobra"
)

func ansibleInventory(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var field string
	var site string
	var tenant string
	result := &cobra.Command{
		Use:   "ansible-inventory",
		Short: "Print the Ansible inventory NetBox describes, one group per field value",
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			markup, e := c.AnsibleInventoryMarkup(
				context.Background(),
				field,
				site,
				tenant,
			)

			if e != nil {
				t.Exitln(e)

				return
			}

			t.Line(markup)
		},
	}
	result.Flags().StringVar(
		&field,
		gonetboxdConstant.Field,
		gonetboxdConstant.AnsibleField,
		"custom field whose values become the groups",
	)
	result.Flags().StringVar(
		&site,
		gonetboxdConstant.Site,
		"",
		"site the caller dials from; a host at another site is dialled at its tunnel address",
	)
	result.Flags().StringVar(
		&tenant,
		gonetboxdConstant.Tenant,
		"",
		"tenants the inventory keeps to, comma-separated; a host of another tenant or none is left out",
	)

	return result
}
