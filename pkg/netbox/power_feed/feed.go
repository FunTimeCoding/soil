package power_feed

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Feed struct {
	Identifier int64
	Name       string
	Raw        *netbox.PowerFeed
}
