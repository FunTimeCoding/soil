package tag

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Tag struct {
	Identifier int64
	Name       string
	Slug       string
	Raw        *netbox.Tag
	Nested     *netbox.NestedTagRequest
}
