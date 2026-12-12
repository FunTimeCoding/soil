package cable

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Cable struct {
	Identifier  int64
	Name        string
	Description string
	Status      string
	SideA       string
	SideB       string
	Link        string
	Raw         *netbox.Cable
}
