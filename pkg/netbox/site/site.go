package site

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Site struct {
	Identifier int64
	Name       string
	Slug       string
	Raw        *netbox.Site
}
