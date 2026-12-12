package site

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(s *netbox.Site) *Site {
	return &Site{
		Identifier: s.GetId(),
		Name:       s.GetName(),
		Slug:       s.GetSlug(),
		Raw:        s,
	}
}
