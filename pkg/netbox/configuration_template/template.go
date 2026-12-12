package configuration_template

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Template struct {
	Identifier int64
	Name       string
	Raw        *netbox.ConfigTemplate
}
