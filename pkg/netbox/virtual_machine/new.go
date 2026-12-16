package virtual_machine

import (
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/tag"
)

func New(v *netbox.VirtualMachine) *Machine {
	var cluster string

	if v.Cluster.IsSet() {
		cluster = v.Cluster.Get().GetName()
	}

	var site string

	if v.Site.IsSet() {
		site = v.Site.Get().GetName()
	}

	tenant := constant.NoTenant

	if v.Tenant.IsSet() && v.Tenant.Get() != nil {
		tenant = v.Tenant.Get().GetName()
	}

	var address string

	if v.PrimaryIp4.IsSet() {
		address = v.PrimaryIp4.Get().GetDisplay()
	}

	var role string

	if v.Role.IsSet() && v.Role.Get() != nil {
		role = v.Role.Get().GetName()
	}

	configuration, _ := v.ConfigContext.(map[string]any)
	local, _ := v.LocalContextData.(map[string]any)
	status := v.GetStatus()

	return &Machine{
		Configuration:  configuration,
		LocalContext:   local,
		CustomFields:   v.CustomFields,
		Identifier:     v.GetId(),
		Name:           v.GetName(),
		Cluster:        cluster,
		Site:           site,
		Tenant:         tenant,
		Status:         string(status.GetValue()),
		Role:           role,
		PrimaryAddress: address,
		Tags:           tag.Names(v.Tags),
		Raw:            v,
	}
}
