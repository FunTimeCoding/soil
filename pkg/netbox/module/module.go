package module

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Module struct {
	Identifier  int64
	Name        string
	Description string
	Raw         *netbox.Module
}
