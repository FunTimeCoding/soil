package service_tester

import (
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
)

func SeedTenantHosts(c *mock_client.Client) {
	playbook := map[string]any{constant.AnsibleField: []string{"echo"}}
	alfa := c.SeedVirtualMachine("alfa")
	alfa.Status = constant.StatusActive
	alfa.Tenant = "golf"
	alfa.CustomFields = playbook
	bravo := c.SeedVirtualMachine("bravo")
	bravo.Status = constant.StatusActive
	bravo.Tenant = "hotel"
	bravo.CustomFields = playbook
	charlie := c.SeedDevice("charlie")
	charlie.Status = constant.StatusActive
	charlie.Tenant = "golf"
	charlie.CustomFields = playbook
	delta := c.SeedDevice("delta")
	delta.Status = constant.StatusActive
	delta.Tenant = netboxConstant.NoTenant
	delta.CustomFields = playbook
}
