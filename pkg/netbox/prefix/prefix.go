package prefix

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Prefix struct {
	Identifier  int64
	Network     string
	Description string
	Raw         *netbox.Prefix
}
