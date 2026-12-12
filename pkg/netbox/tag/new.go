package tag

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(t *netbox.Tag) *Tag {
	return &Tag{
		Identifier: t.GetId(),
		Name:       t.GetName(),
		Slug:       t.GetSlug(),
		Raw:        t,
		Nested: &netbox.NestedTagRequest{
			Color: t.Color,
			Name:  t.Name,
			Slug:  t.Slug,
		},
	}
}
