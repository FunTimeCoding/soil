package prefix

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Prefix struct {
	Identifier  int64
	Name        string
	Description string
	Raw         *netbox.Prefix
}
