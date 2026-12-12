package device_bay_template

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.DeviceBayTemplate) *Template {
	return &Template{Identifier: v.GetId(), Model: v.GetName(), Raw: v}
}
