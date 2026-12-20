package device

import (
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/helper"
	"github.com/funtimecoding/soil/pkg/netbox/tag"
)

func New(v *netbox.Device) *Device {
	var address string
	var name string
	var tenant string
	var comment string

	if v.PrimaryIp4.IsSet() {
		address = v.PrimaryIp4.Get().GetDisplay()
	} else {
		address = constant.NoPrimaryAddress
	}

	var management string

	if o := v.OobIp.Get(); o != nil {
		management = o.GetDisplay()
	}

	if v.Name.IsSet() {
		name = v.GetName()
	} else {
		name = constant.NoName
	}

	if v.Tenant.IsSet() {
		tenant = v.Tenant.Get().GetName()
	} else {
		tenant = constant.NoTenant
	}

	if v.Comments == nil {
		comment = constant.NoComment
	} else {
		comment = v.GetComments()
	}

	configuration, _ := v.ConfigContext.(map[string]any)
	local, _ := v.LocalContextData.(map[string]any)
	status := v.GetStatus()

	return &Device{
		Configuration:     configuration,
		LocalContext:      local,
		CustomFields:      v.CustomFields,
		Identifier:        v.GetId(),
		Name:              name,
		Role:              v.Role.GetName(),
		Type:              v.DeviceType.GetDisplay(),
		Site:              v.Site.GetName(),
		Tenant:            tenant,
		Status:            string(status.GetValue()),
		Serial:            v.GetSerial(),
		Comment:           comment,
		PrimaryAddress:    address,
		ManagementAddress: management,
		Tags:              tag.Names(v.Tags),
		Link:              helper.ToWebLink(v.GetUrl()),
		Raw:               v,
	}
}
