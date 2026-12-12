package notification_group

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.NotificationGroup) *Group {
	return &Group{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
