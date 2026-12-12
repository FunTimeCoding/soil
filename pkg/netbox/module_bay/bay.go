package module_bay

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Bay struct {
	Identifier  int64
	Name        string
	Description string
	Raw         *netbox.ModuleBay
}
