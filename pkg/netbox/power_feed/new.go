package power_feed

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.PowerFeed) *Feed {
	return &Feed{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
